// Package unscoped reports the routes that lose each check of a token's scopes, since a Without
// that names one of them takes off all. Line numbers are those of go.laravel.com v0.7.0.
package unscoped

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/auth/scope"
	"github.com/mpyw/laravel-go-lint/internal/route/chain"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
)

// words report a Without of one check of scopes that takes off another. The two that
// auth makes have one type (auth/scopes.go:79-89), and Without compares types
// (web/web.go:217).
const words = "Without takes off %s too, since it leaves out every check of scopes, whatever it names: remove it, and register the route on a router without %s"

// A check is a check of scopes with constant names that a method of a router or of a
// route is given: Middleware, or Without.
type check struct {
	call *ast.CallExpr
	kind string
	// names are sorted, and each is there once: their order says nothing.
	names   []string
	without bool
	// route is whether the method is a route's.
	route bool
}

// same reports whether both checks let in the same tokens. With one name, all and any of
// them are one check.
func (c check) same(other check) bool {
	return (c.kind == other.kind || len(c.names) == 1) && slices.Equal(c.names, other.names)
}

// Run reports each Without of a check of scopes that takes another off too, one that the
// code doesn't name in a Without, when the code shows that the other is meant to stay: it is
// added after the Without, or to the same route, or the Without names one that is there.
func Run(pass *analysis.Pass) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == "go.laravel.com/auth" }) {
		return
	}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	routers := chain.New(pass.TypesInfo, in)
	inner, reported := map[ast.Expr]bool{}, map[*ast.CallExpr]bool{}
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if _, on := routers.Method(call); on != nil {
			inner[ast.Unparen(on)] = true
		}
		// A longer chain of calls says more.
		if inner[call] || tests.Has(call.Pos()) {
			return
		}
		checks, ok := checksOf(pass.TypesInfo, routers, call)
		if !ok {
			return
		}
		for i, out := range checks {
			if !out.without || reported[out.call] {
				continue
			}
			there := slices.ContainsFunc(checks[:i], func(c check) bool { return !c.without && c.same(out) })
			for j, lost := range checks {
				meant := j > i || lost.route && out.route || there
				named := slices.ContainsFunc(checks, func(c check) bool { return c.without && c.same(lost) })
				if lost.without || named || !meant {
					continue
				}
				reported[out.call] = true
				pass.ReportRangef(out.call, words, types.ExprString(lost.call), types.ExprString(out.call))

				break
			}
		}
	})
}

// checksOf are the checks of scopes that the router or the route e is given, and those that it
// leaves out, in their order. It returns false when it leaves out one without a constant
// name, which may stand for each of them, or something else that may be one.
func checksOf(info *types.Info, routers chain.Reader, e ast.Expr) (checks []check, ok bool) {
	for name, call := range routers.Calls(e) {
		if name != "Middleware" && name != "Without" {
			continue
		}
		_, router := registration.RouterMethod(info, call)
		var given []check
		for _, arg := range call.Args {
			kind, made := scope.Check(info, arg)
			if made == nil {
				if name == "Without" && (call.Ellipsis.IsValid() || types.IsInterface(info.TypeOf(arg))) {
					return nil, false
				}

				continue
			}
			c := check{call: made, kind: kind, without: name == "Without", route: router == nil}
			for _, arg := range made.Args {
				value := info.Types[arg].Value
				if value == nil {
					return nil, false
				}
				c.names = append(c.names, constant.StringVal(value))
			}
			if c.without && len(c.names) == 0 {
				return nil, false
			}
			slices.Sort(c.names)
			c.names = slices.Compact(c.names)
			given = append(given, c)
		}
		checks = append(given, checks...)
	}

	return checks, true
}

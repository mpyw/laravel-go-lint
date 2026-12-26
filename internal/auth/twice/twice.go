// Package twice reports two of one thing for which auth takes only one: two auth.Session
// middleware in one stack, and two providers of one user type in laravel.Options.Users.
package twice

import (
	"go/ast"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/auth/application"
	"github.com/mpyw/laravel-go-lint/internal/auth/stacks"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
)

// Run reports, outside tests, each auth.Session of a route whose place a later one of another
// user type takes, and each second provider of a user type in the options.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var routes []analysis.Diagnostic
	without := false
	for n := range in.PreorderSeq((*ast.CallExpr)(nil)) {
		call := n.(*ast.CallExpr)
		switch name := routerMethod(pass, call); {
		case pathvalue.InTest(pass, n):
		case name == "Middleware" && !call.Ellipsis.IsValid():
			routes = append(routes, stacks.Overtaken(pass, call.Args, "this route")...)
		case name == "Without":
			// It may take the later guard out again.
			without = without || slices.ContainsFunc(call.Args, func(e ast.Expr) bool {
				return stacks.User(pass, e) != nil || call.Ellipsis.IsValid() || types.IsInterface(pass.TypesInfo.TypeOf(e))
			})
		}
	}
	if !without {
		for _, d := range routes {
			pass.Report(d)
		}
	}
	for _, list := range application.Lists(pass, in) {
		if !pathvalue.InTest(pass, list) {
			providers(pass, list)
		}
	}
}

// routerMethod gives the name of the method of a router, or of a route, that call calls, or "".
func routerMethod(pass *analysis.Pass, call *ast.CallExpr) string {
	name, _ := registration.RouterMethod(pass.TypesInfo, call)
	if name == "" {
		name, _ = registration.RouteMethod(pass.TypesInfo, call)
	}

	return name
}

// providers reports the first provider of a list whose user type an earlier one has, as
// laravel.New does (users.go:31).
func providers(pass *analysis.Pass, lit *ast.CompositeLit) {
	var users, values []types.Type
	for _, elt := range lit.Elts {
		call, ok := application.Element(elt).(*ast.CallExpr)
		if !ok {
			continue
		}
		user := application.UserOf(pass.TypesInfo, call)
		if user == nil {
			continue
		}
		value := pass.TypesInfo.TypeOf(call.Args[0])
		at := slices.IndexFunc(users, func(t types.Type) bool { return types.Identical(t, user) })
		if at < 0 {
			users, values = append(users, user), append(values, value)
			continue
		}
		// %T writes the type that a value of an interface holds, which isn't known.
		if types.IsInterface(value) || types.IsInterface(values[at]) {
			return
		}
		if words := schema.TypeWords("Options.Users has two for %s, %s and %s: keep one", user, values[at], value); words != "" {
			pass.ReportRangef(call, "%s", words)
		}

		return
	}
}

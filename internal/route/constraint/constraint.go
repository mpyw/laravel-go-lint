// Package constraint reports two constraints of go.laravel.com/routing that
// stop the application from booting: one that the Where of a route puts on a
// parameter that the route is certain to lack, for which
// (*routing.Router).Handler returns an error, and a pattern of routing.Matches
// that doesn't compile, for which Matches panics. It also reports a
// routing.In without values, with which the application boots, and no route answers.
// The framework goes on as if the route weren't there, so a fallback, a public file, or a
// route of another domain may answer (routing/table.go:370-405).
// Line numbers are those of go.laravel.com v0.6.0.
//
// The Where of a router isn't read. It applies to the routes that have the
// parameter, and leaves the others alone (routing/constraint.go:95-98).
package constraint

import (
	"fmt"
	"go/ast"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
)

// Run reports each wrong constraint of a package. whole has the routes whose
// parameters are all known.
func Run(pass *analysis.Pass, whole table.Whole) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		problem := ""
		if at := valueless(pass, call); at != nil {
			pass.ReportRangef(at, "a route with this constraint answers no request that has the parameter, since routing.In is given no values: give it the values that it accepts")
		}
		if name, route := registration.RouteMethod(pass.TypesInfo, call); name == "Where" {
			problem = restricted(pass, whole, route, call.Args[0])
		} else if fn := typeutil.StaticCallee(pass.TypesInfo, call); fn != nil && fn.FullName() == "go.laravel.com/routing.Matches" {
			problem = uncompiled(pass, call.Args[0])
		}
		if problem != "" {
			pass.ReportRangef(call.Args[0], "%s", problem)
		}
	})
}

// valueless is the call of routing.In without values that call, a Where of a
// route or of a router, is given, or nil. It accepts no parameter
// (routing/constraint.go:74-78). A test may ask for that.
func valueless(pass *analysis.Pass, call *ast.CallExpr) *ast.CallExpr {
	name, _ := registration.RouteMethod(pass.TypesInfo, call)
	if name == "" {
		name, _ = registration.RouterMethod(pass.TypesInfo, call)
	}
	if name != "Where" || len(call.Args) != 2 || strings.HasSuffix(pass.Fset.Position(call.Pos()).Filename, "_test.go") {
		return nil
	}
	given, ok := ast.Unparen(call.Args[1]).(*ast.CallExpr)
	if !ok || len(given.Args) != 0 {
		return nil
	}
	if fn := typeutil.StaticCallee(pass.TypesInfo, given); fn == nil || fn.FullName() != "go.laravel.com/routing.In" {
		return nil
	}

	return given
}

// restricted is what the framework says of a route whose Where names a
// parameter that it lacks (routing/constraint.go:139-147), or "" when it may
// have the parameter. The router that a function is given may have a prefix or
// a domain with any parameter, so only a name that no parameter can have is
// certain to be missing there. A fallback's constraints aren't checked
// (routing/table.go:151-177).
func restricted(pass *analysis.Pass, whole table.Whole, route, name ast.Expr) string {
	parameter, ok := registration.Text(pass.TypesInfo, name)
	if !ok {
		return ""
	}
	method, call := registration.Registering(pass.TypesInfo, route)
	if method == "" || method == "Fallback" {
		return ""
	}
	params, known := whole[call]
	if uri.Nameable(parameter) && (!known || slices.Contains(params, parameter)) {
		return ""
	}

	return hint.Add(fmt.Sprintf("it restricts the parameter %q, but the route has no such parameter", parameter), bare(pass, call, parameter))
}

// bare is the hint for a name that is all that the path has between the braces of a
// parameter, such as post:slug. Where takes the parameter's name alone. It is "" when the
// call that registers the route doesn't show such a path, or the framework can't read it.
func bare(pass *analysis.Pass, call *ast.CallExpr, written string) string {
	r, _ := registration.Of(pass.TypesInfo, call)
	if uri.Problem(r.Path) != "" || !slices.Contains(strings.Split(r.Path, "/"), "{"+written+"}") {
		return ""
	}
	// What follows the name is a field, a ?, or a "...", since the framework reads the path.
	end := strings.IndexAny(written, ":?.")

	return fmt.Sprintf("write %q", written[:end])
}

// uncompiled is what routing.Matches panics with for a constant pattern, or ""
// when the pattern compiles or isn't a constant (routing/constraint.go:86-93).
// What compiles is the pattern in a group between anchors: \Q[ compiles only
// alone, and a)(?:b only there.
func uncompiled(pass *analysis.Pass, pattern ast.Expr) string {
	text, ok := registration.Text(pass.TypesInfo, pattern)
	if !ok {
		return ""
	}
	if _, err := regexp.Compile(`^(?:` + text + `)$`); err != nil {
		return fmt.Sprintf("routing.Matches: %v", err)
	}

	return ""
}

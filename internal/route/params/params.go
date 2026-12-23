// Package params reports the parameters of a named route's URL that
// go.laravel.com/urls can't read as names and values in pairs, whatever route
// the URL is of.
package params

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

// The framework's words (urls/urls.go:270, :277), which
// TestParametersAreReadAsTheFrameworkDoes holds to its source.
const (
	notPairs  = "give the parameters as names and values in pairs, or as one urls.Params"
	notString = "the parameter name %v isn't a string"
)

const generator = "(*go.laravel.com/urls.Generator)."

// functions are the functions and methods of urls and web that take the
// parameters of a named route last, which TestFunctionsAreTheFrameworks reads
// from their source.
var functions = map[string]bool{
	"go.laravel.com/urls.Route":                     true,
	"go.laravel.com/urls.SignedRoute":               true,
	"go.laravel.com/urls.TemporarySignedRoute":      true,
	"go.laravel.com/urls.TemporarySignedRouteUntil": true,
	generator + "Route":                             true,
	generator + "SignedRoute":                       true,
	generator + "TemporarySignedRoute":              true,
	generator + "TemporarySignedRouteUntil":         true,
	"go.laravel.com/web.RedirectRoute":              true,
}

// Run reports each call whose parameters no route can take.
//
// The framework reads the parameters by the route's own (urls/urls.go:252).
// One value alone is the value of a route's only parameter, and values that
// start with anything but a string are models, which it matches to the
// parameters by their types. So what it says of those depends on the route,
// which the call doesn't show. From two parameters on, a string at the start
// makes them names and values for every route, and only those are read here.
//
// The report leaves out the start of the framework's message, which names the
// route: `urls: route "posts.show": `.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || !functions[fn.FullName()] {
			return
		}
		// The type of a method expression, as in (*urls.Generator).Route,
		// has the receiver first. A slice given as params... is one argument
		// here, and so is one call of several results, as in Route(link()).
		first := pass.TypesInfo.TypeOf(call.Fun).(*types.Signature).Params().Len() - 1
		if len(call.Args) < first+2 || !isString(pass.TypesInfo, call.Args[first]) {
			return
		}
		params := call.Args[first:]
		if len(params)%2 != 0 {
			pass.ReportRangef(call, notPairs)
			return
		}
		for i := 2; i < len(params); i += 2 {
			if isString(pass.TypesInfo, params[i]) {
				continue
			}
			// The framework stops at the first name that isn't a string. One
			// of an interface type may hold a string.
			if name, ok := printed(pass.TypesInfo, params[i]); ok {
				pass.ReportRangef(params[i], notString, name)
			}

			return
		}
	})
}

// isString reports whether e is of the type string itself. The framework
// asserts a name to it, which a type defined as a string fails.
func isString(info *types.Info, e ast.Expr) bool {
	return types.Identical(info.TypeOf(e), types.Typ[types.String])
}

// printed is what %v prints for e, when e is nil or a constant that fmt
// prints without calling a method of its type. A constant that isn't a text,
// a whole number, or a bool has no text here.
func printed(info *types.Info, e ast.Expr) (string, bool) {
	tv := info.Types[e]
	if tv.IsNil() {
		return "<nil>", true
	}
	if tv.Value == nil || types.NewMethodSet(tv.Type).Len() > 0 {
		return "", false
	}
	switch kind := tv.Type.Underlying().(*types.Basic).Info(); {
	case kind&types.IsString != 0:
		return constant.StringVal(tv.Value), true
	case kind&(types.IsInteger|types.IsBoolean) != 0:
		return tv.Value.ExactString(), true
	}

	return "", false
}

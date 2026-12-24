// Package params reports the parameters of a named route's URL that
// go.laravel.com/urls can't read as names and values in pairs, whatever route
// the URL is of. It also reads those that it can, for package named.
package params

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/route/registration"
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

// Given reads a call that builds the URL of a named route of the
// application: the route's name, and the names of the parameters that it
// gives, each with whether the framework takes its value as one. It takes nil
// and an empty text as none (urls/urls.go:491-500).
//
// Of a call of urls.Has, which builds none, it gives only the name.
//
// The name is "" when it isn't a constant. It returns false for parameters
// that aren't all known, such as params..., and for a value alone and for
// models, whose names the framework reads from the route. It also does for the
// methods of *urls.Generator. An application
// doesn't give its generator away, so the one of such a call has routes of
// its own.
func Given(info *types.Info, call *ast.CallExpr) (route string, given map[string]bool, ok bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn != nil && fn.FullName() == "go.laravel.com/urls.Has" && len(call.Args) == 2 {
		route, _ = registration.Text(info, call.Args[1])

		return route, nil, false
	}
	if fn == nil || !functions[fn.FullName()] || fn.Signature().Recv() != nil {
		return "", nil, false
	}
	// The name is after the context, which only web.RedirectRoute lacks. One
	// call may give all the arguments, as in Route(link()).
	first := fn.Signature().Params().Len() - 1
	if len(call.Args) < first {
		return "", nil, false
	}
	route, _ = registration.Text(info, call.Args[min(1, first-1)])
	given, ok = namesOf(info, call.Args[first:])
	if !ok || !strings.Contains(fn.Name(), "Signed") {
		return route, given, ok
	}
	// A signed URL adds parameters of its own. The framework refuses a call
	// that gives one of them, before it looks for a missing one
	// (urls/urls.go:320-326).
	for _, own := range []string{"signature", "expires"} {
		if _, taken := given[own]; taken {
			return "", nil, false
		}
	}
	given["expires"] = strings.HasPrefix(fn.Name(), "Temporary")

	return route, given, true
}

// namesOf reads names and values in pairs, or one urls.Params literal. Of
// two values of one name, the last counts.
func namesOf(info *types.Info, params []ast.Expr) (map[string]bool, bool) {
	given := map[string]bool{}
	if len(params) == 1 {
		lit, ok := ast.Unparen(params[0]).(*ast.CompositeLit)
		if !ok || types.TypeString(types.Unalias(info.TypeOf(lit)), nil) != "go.laravel.com/urls.Params" {
			return nil, false
		}
		for _, e := range lit.Elts {
			pair := e.(*ast.KeyValueExpr)
			name, ok := registration.Text(info, pair.Key)
			if !ok {
				return nil, false
			}
			given[name] = !isBlank(info, pair.Value)
		}

		return given, true
	}
	if len(params)%2 != 0 {
		return nil, false
	}
	for i := 0; i < len(params); i += 2 {
		if !isString(info, params[i]) {
			return nil, false
		}
		name, ok := registration.Text(info, params[i])
		if !ok {
			return nil, false
		}
		given[name] = !isBlank(info, params[i+1])
	}

	return given, true
}

// isBlank reports whether e is nil, or a constant that fmt prints as an
// empty text.
func isBlank(info *types.Info, e ast.Expr) bool {
	tv := info.Types[e]
	if tv.Value == nil {
		return tv.IsNil()
	}

	return tv.Value.Kind() == constant.String && constant.StringVal(tv.Value) == "" && types.NewMethodSet(tv.Type).Len() == 0
}

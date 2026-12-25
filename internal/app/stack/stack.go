// Package stack checks the middleware that an application adds beside a default one, to
// loosen it.
package stack

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
)

// loosens are the settings of each default middleware that only loosen it, and the stacks
// that another one added to them runs beside the default one.
var loosens = map[string]struct{ settings, stacks []string }{
	"TrimStrings":         {[]string{"Except"}, []string{"Global", "Web", "API"}},
	"ConvertEmptyStrings": {[]string{"Except"}, []string{"Global", "Web", "API"}},
	"EncryptCookies":      {[]string{"Except"}, []string{"Web"}},
	"ValidateCSRFToken":   {[]string{"Except", "AllowSameSite"}, []string{"Web"}},
}

// Run reports each middleware of an application's function that loosens nothing.
func Run(pass *analysis.Pass) {
	others := pass.ResultOf[removed.Analyzer].([]*removed.Set)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	for _, fn := range removed.Functions(pass, in) {
		own := &removed.Set{}
		own.Scan(pass, fn.Body, nil)
		all, types := own.All, own.Types
		for _, other := range others {
			all, types = all || other.All, slices.Concat(types, other.Types)
		}
		if !all {
			check(pass, fn, types)
		}
	}
}

// check reports the middleware that the function adds, when it does nothing else with its
// stacks than add to them and take out of them.
func check(pass *analysis.Pass, fn removed.Function, gone []string) {
	param := pass.TypesInfo.Defs[fn.Param]
	// used are the uses of the parameter that the check knows.
	used := map[*ast.Ident]bool{}
	use := func(e ast.Expr) {
		if id, ok := ast.Unparen(e).(*ast.Ident); ok {
			used[id] = true
		}
	}
	var added []struct {
		call  *ast.CallExpr
		stack string
	}
	known := true
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			switch name, stack, of := removed.Method(pass, n); name {
			case "Append", "Prepend":
				use(of)
				added = append(added, struct {
					call  *ast.CallExpr
					stack string
				}{n, stack})
			case "Remove", "Replace":
				use(of)
			}
		case *ast.SelectorExpr:
			if n.Sel.Name == "Proxies" {
				use(n.X)
			}
		case *ast.Ident:
			known = known && (pass.TypesInfo.Uses[n] != param || used[n])
		}

		return known
	})
	if !known {
		return
	}
	for _, a := range added {
		for _, arg := range a.call.Args {
			report(pass, fn.Param.Name, a.stack, arg, gone)
		}
	}
}

// report reports arg when it is written out, and only loosens the default middleware.
func report(pass *analysis.Pass, m, stack string, arg ast.Expr, gone []string) {
	e := ast.Unparen(arg)
	if u, ok := e.(*ast.UnaryExpr); ok && u.Op == token.AND {
		e = ast.Unparen(u.X)
	}
	lit, ok := e.(*ast.CompositeLit)
	if !ok {
		return
	}
	kind := removed.Named(pass.TypesInfo.TypeOf(lit), removed.MiddlewarePath)
	rule, ok := loosens[kind]
	if !ok || !slices.Contains(rule.stacks, stack) || slices.Contains(gone, kind) {
		return
	}
	var settings []string
	for _, element := range lit.Elts {
		kv, ok := element.(*ast.KeyValueExpr)
		if !ok {
			return
		}
		name := kv.Key.(*ast.Ident).Name
		if !slices.Contains(rule.settings, name) || !set(pass, kv.Value) {
			return
		}
		settings = append(settings, name)
	}
	if len(settings) == 0 {
		return
	}
	slices.Sort(settings)
	slices.Reverse(settings)
	has := "has"
	if len(settings) > 1 {
		has = "have"
	}
	pass.Reportf(arg.Pos(), "the %s of this middleware.%s %s no effect, since the default one still runs without it: give it to %s.Replace instead", strings.Join(settings, " and "), kind, has, m)
}

// set reports whether value may loosen something: it isn't false, nil, or an empty list.
func set(pass *analysis.Pass, value ast.Expr) bool {
	v := pass.TypesInfo.Types[value]
	if v.IsNil() || v.Value != nil && v.Value.Kind() == constant.Bool && !constant.BoolVal(v.Value) {
		return false
	}
	if t := pass.TypesInfo.TypeOf(value).Underlying(); t == types.Typ[types.Bool] && v.Value == nil {
		return false
	}
	lit, ok := ast.Unparen(value).(*ast.CompositeLit)

	return !ok || len(lit.Elts) > 0
}

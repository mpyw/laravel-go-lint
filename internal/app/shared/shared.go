// Package shared reports writes, made while a request is served, to what every request
// shares: the application's one Config (config/config.go:34-35), and a feature flag that a
// package variable holds, which Before and ForGuests write (feature/feature.go:119-132). A
// function with a *web.Request parameter serves a request, and no other code is certain
// to run after the application has started. Line numbers are those of go.laravel.com
// v0.5.0.
package shared

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const (
	feature = "go.laravel.com/feature"
	before  = "(*" + feature + ".Flag[S, V]).Before"
	guests  = "(*" + feature + ".Flag[S, V]).ForGuests"

	configFrom = "go.laravel.com/config.From"
	appConfig  = "(*go.laravel.com.App).Config"
)

// Run reports the writes in the functions that serve a request. Tests may write as they
// please, so test files are left alone.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	nodes := []ast.Node{(*ast.CallExpr)(nil), (*ast.AssignStmt)(nil), (*ast.IncDecStmt)(nil)}
	in.WithStack(nodes, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || !serving(pass.TypesInfo, stack) || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return true
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			flag(pass, n)
		case *ast.IncDecStmt:
			write(pass, stack, n.X, nil)
		case *ast.AssignStmt:
			for _, lhs := range n.Lhs {
				write(pass, stack, lhs, n.Rhs)
			}
		}

		return true
	})
}

// serving reports whether a function around the node has a *web.Request parameter.
func serving(info *types.Info, stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(n ast.Node) bool { return serves(info, n) })
}

// serves reports whether n is a function with a *web.Request parameter.
func serves(info *types.Info, n ast.Node) bool {
	params, _ := parameters(info, n)

	return slices.ContainsFunc(params, func(v *types.Var) bool { return isRequest(v.Type()) })
}

// parameters are those of a function, with a method's receiver. It is false for another
// node.
func parameters(info *types.Info, n ast.Node) ([]*types.Var, bool) {
	var t types.Type
	switch f := n.(type) {
	case *ast.FuncDecl:
		t = info.Defs[f.Name].Type()
	case *ast.FuncLit:
		t = info.TypeOf(f)
	default:
		return nil, false
	}
	sig := t.(*types.Signature)
	params := slices.Collect(sig.Params().Variables())
	if recv := sig.Recv(); recv != nil {
		params = append(params, recv)
	}

	return params, true
}

func isRequest(t types.Type) bool {
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(p.Elem()).(*types.Named)

	return ok && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == "go.laravel.com/web" && named.Obj().Name() == "Request"
}

// write reports lhs when it writes into the Config that every request shares: a chain of
// fields, elements, and pointers from config.From(r) or app.Config(). There is no fix for
// one of values, or a key, that comes from a variable of the function, as a request's does:
// no code before the start has it.
func write(pass *analysis.Pass, stack []ast.Node, lhs ast.Expr, values []ast.Expr) {
	for e := lhs; ; {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
			values = append(slices.Clip(values), x.Index)
		case *ast.StarExpr:
			e = x.X
		case *ast.CallExpr:
			if !isConfig(pass.TypesInfo, stack, x) {
				return
			}
			fix := ": set it before the application starts"
			if usesLocal(pass.TypesInfo, values) {
				fix = ""
			}
			pass.ReportRangef(lhs, "this changes the configuration of every request, since they all share one Config%s", fix)

			return
		default:
			return
		}
	}
}

// isConfig reports whether call gives the Config of the application that serves the
// request: config.From of the request or its context, or the Config method of an App that
// lasts. A handler that makes an application of its own may change that one.
func isConfig(info *types.Info, stack []ast.Node, call *ast.CallExpr) bool {
	switch nameOf(info, call) {
	case configFrom:
		of := ast.Unparen(call.Args[0])
		if c, ok := of.(*ast.CallExpr); ok && len(c.Args) == 0 {
			// r.Context().
			if sel, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr); ok && sel.Sel.Name == "Context" {
				of = sel.X
			}
		}

		return lasts(info, stack, of)
	case appConfig:
		// A method is only called through a selector.
		return lasts(info, stack, ast.Unparen(call.Fun).(*ast.SelectorExpr).X)
	}

	return false
}

// lasts reports whether e is what the function was given, and not made by it: a parameter
// that nothing changes, of the outermost function of stack or of one that serves a
// request, a package variable, or a field of either.
func lasts(info *types.Info, stack []ast.Node, e ast.Expr) bool {
	var id *ast.Ident
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		if info.Selections[x] != nil {
			return lasts(info, stack, x.X)
		}
		id = x.Sel
	default:
		return false
	}
	v, _ := info.Uses[id].(*types.Var)
	if v == nil {
		return false
	}
	if v.Parent() == v.Pkg().Scope() {
		return true
	}
	outermost := true
	for _, n := range stack {
		params, ok := parameters(info, n)
		if !ok {
			continue
		}
		if (outermost || serves(info, n)) && slices.Contains(params, v) {
			return !variable.Changed(info, n, v)
		}
		outermost = false
	}

	return false
}

// usesLocal reports whether one of the expressions uses a name that a function around it
// declares, and not the expression itself.
func usesLocal(info *types.Info, expressions []ast.Expr) bool {
	found := false
	for _, e := range expressions {
		ast.Inspect(e, func(n ast.Node) bool {
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			// A field or a method has no scope.
			obj := info.Uses[id]
			if _, ok := obj.(*types.PkgName); !ok && obj != nil && obj.Parent() != nil {
				found = found || obj.Parent() != obj.Pkg().Scope() && (obj.Pos() < e.Pos() || e.End() <= obj.Pos())
			}

			return true
		})
	}

	return found
}

func nameOf(info *types.Info, call *ast.CallExpr) string {
	fn, _ := typeutil.Callee(info, call).(*types.Func)
	if fn == nil {
		return ""
	}

	return fn.Origin().FullName()
}

// flag reports a Before or ForGuests of a flag that a package variable holds.
func flag(pass *analysis.Pass, call *ast.CallExpr) {
	name := nameOf(pass.TypesInfo, call)
	if name != before && name != guests {
		return
	}
	// A method is only called through a selector.
	sel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	v := packageVariable(pass.TypesInfo, sel.X)
	if v == nil {
		return
	}
	fix := ": call " + sel.Sel.Name + " where the flag is defined"
	if usesLocal(pass.TypesInfo, call.Args) {
		fix = ""
	}
	pass.ReportRangef(sel.Sel, "this changes %s for every request, since they all share the flag%s", v.Name(), fix)
}

// packageVariable is the package variable that e reads, itself or through calls of Before and
// ForGuests, which return the flag, or nil.
func packageVariable(info *types.Info, e ast.Expr) *types.Var {
	var id *ast.Ident
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		// A field has no scope, so it isn't a package variable.
		id = x.Sel
	case *ast.CallExpr:
		if name := nameOf(info, x); name != before && name != guests {
			return nil
		}
		// A method is only called through a selector.
		return packageVariable(info, ast.Unparen(x.Fun).(*ast.SelectorExpr).X)
	default:
		return nil
	}
	v, _ := info.Uses[id].(*types.Var)
	// A method expression may name the type through an alias, which is no variable.
	if v == nil || v.Parent() != v.Pkg().Scope() {
		return nil
	}

	return v
}

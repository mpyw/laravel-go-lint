// Package shared reports writes, made while a request is served, to what every request
// shares: the application's one Config (config/config.go:34-35), and a feature flag,
// whose Before and ForGuests write it without a lock (feature/feature.go:119-132). A
// function with a *web.Request parameter serves a request, and no other code is certain
// to run after the application has started. Line numbers are those of go.laravel.com
// v0.5.0.
package shared

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	feature = "go.laravel.com/feature"
	before  = "(*" + feature + ".Flag[S, V]).Before"
	guests  = "(*" + feature + ".Flag[S, V]).ForGuests"

	configFrom = "go.laravel.com/config.From"
	appConfig  = "(*go.laravel.com.App).Config"

	configWords = "this changes the configuration of every request, since they all share one Config: set it before the application starts"
)

// Run reports the writes in the functions that serve a request. Tests may write as they
// please, so test files are left alone.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	types := []ast.Node{(*ast.CallExpr)(nil), (*ast.AssignStmt)(nil), (*ast.IncDecStmt)(nil)}
	in.WithStack(types, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || !serving(pass.TypesInfo, stack) || strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return true
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			flag(pass, n)
		case *ast.IncDecStmt:
			write(pass, n.X)
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				for _, lhs := range n.Lhs {
					write(pass, lhs)
				}
			}
		}

		return true
	})
}

// serving reports whether a function around the node has a *web.Request parameter.
func serving(info *types.Info, stack []ast.Node) bool {
	for _, n := range stack {
		var sig types.Type
		switch f := n.(type) {
		case *ast.FuncDecl:
			sig = info.Defs[f.Name].Type()
		case *ast.FuncLit:
			sig = info.TypeOf(f)
		default:
			continue
		}
		params := sig.(*types.Signature).Params()
		for i := range params.Len() {
			if isRequest(params.At(i).Type()) {
				return true
			}
		}
	}

	return false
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
// fields, elements, and pointers from config.From(ctx) or app.Config().
func write(pass *analysis.Pass, lhs ast.Expr) {
	for e := lhs; ; {
		switch x := ast.Unparen(e).(type) {
		case *ast.SelectorExpr:
			e = x.X
		case *ast.IndexExpr:
			e = x.X
		case *ast.StarExpr:
			e = x.X
		case *ast.CallExpr:
			if name := nameOf(pass.TypesInfo, x); name == configFrom || name == appConfig {
				pass.ReportRangef(lhs, configWords)
			}

			return
		default:
			return
		}
	}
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
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || pass.TypesInfo.Selections[sel] == nil || pass.TypesInfo.Selections[sel].Kind() != types.MethodVal {
		return
	}
	v := variable(pass.TypesInfo, sel.X)
	if v == nil {
		return
	}
	pass.ReportRangef(sel.Sel, "this changes %s for every request, without a lock, since they all share the flag: call %s where the flag is defined", v.Name(), sel.Sel.Name)
}

// variable is the package variable that e reads, itself or through calls of Before and
// ForGuests, which return the flag, or nil.
func variable(info *types.Info, e ast.Expr) *types.Var {
	var id *ast.Ident
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		if info.Selections[x] != nil {
			return nil
		}
		id = x.Sel
	case *ast.CallExpr:
		if name := nameOf(info, x); name != before && name != guests {
			return nil
		}
		// A method is only called through a selector.
		return variable(info, ast.Unparen(x.Fun).(*ast.SelectorExpr).X)
	default:
		return nil
	}
	v, _ := info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() == nil || v.Parent() != v.Pkg().Scope() {
		return nil
	}

	return v
}

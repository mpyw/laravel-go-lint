// Package unread checks the writes over HTTP whose response is dropped, so that a status
// that refuses them goes unnoticed.
package unread

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	httpPath    = "go.laravel.com/httpclient"
	laravelPath = "go.laravel.com"
)

// writes are the methods that change something on the server.
var writes = []string{"Post", "Put", "Patch"}

// quiet are the options of a client that fail a refused request, or that may.
var quiet = []string{"EnsureSuccessful", "Retry", "AfterResponse", "Transport", "CheckRedirect"}

// customized is the fact of a package that gives an application's HTTP client options of
// its own, which every client that a function of httpclient starts has.
type customized struct{}

// AFact marks customized as a fact.
func (*customized) AFact() {}

// Customized says whether the package, or one that it imports, sets the HTTP option of
// an application.
var Customized = &analysis.Analyzer{
	Name:       "customized",
	Doc:        "find the packages that set laravel.Options.HTTP",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*customized)(nil)},
	ResultType: reflect.TypeFor[bool](),
	Run: func(pass *analysis.Pass) (any, error) {
		if pass.Pkg.Path() == laravelPath || strings.HasPrefix(pass.Pkg.Path(), laravelPath+"/") {
			return false, nil
		}
		set := custom(pass, pass.ResultOf[inspect.Analyzer].(*inspector.Inspector))
		if set {
			pass.ExportPackageFact(&customized{})
		}

		return set || len(pass.AllPackageFacts()) > 0, nil
	},
}

// Run reports each write whose response the code drops.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	options := pass.ResultOf[Customized].(bool)
	for c := range in.Root().Preorder((*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil)) {
		var lhs []ast.Expr
		var rhs []ast.Expr
		switch n := c.Node().(type) {
		case *ast.AssignStmt:
			lhs, rhs = n.Lhs, n.Rhs
		case *ast.ValueSpec:
			rhs = n.Values
			for _, name := range n.Names {
				lhs = append(lhs, name)
			}
		}
		if len(lhs) != 2 || len(rhs) != 1 || !blank(lhs[0]) || blank(lhs[1]) {
			continue
		}
		call, ok := ast.Unparen(rhs[0]).(*ast.CallExpr)
		if !ok || strings.HasSuffix(pass.Fset.File(call.Pos()).Name(), "_test.go") {
			continue
		}
		method := callee(pass, call)
		if method == nil || !slices.Contains(writes, method.Name()) {
			continue
		}
		app, ok := whole(pass, call)
		if !ok || app && options {
			continue
		}
		var body ast.Node
		var result *ast.FieldList
		for outer := range c.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
			switch fn := outer.Node().(type) {
			case *ast.FuncDecl:
				body, result = fn, fn.Type.Results
			case *ast.FuncLit:
				body, result = fn, fn.Type.Results
			}

			break
		}
		if body == nil || !read(pass, body, result, lhs[1]) {
			continue
		}
		report(pass, call, method)
	}
}

// custom reports whether the package sets the HTTP option of an application.
func custom(pass *analysis.Pass, in *inspector.Inspector) bool {
	option := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		if !ok {
			return false
		}
		field, ok := pass.TypesInfo.Uses[id].(*types.Var)

		return ok && field.IsField() && field.Name() == "HTTP" && field.Pkg() != nil && field.Pkg().Path() == laravelPath
	}
	found := false
	for n := range in.PreorderSeq((*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)) {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			found = found || option(n.Key)
		case *ast.AssignStmt:
			found = found || slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool {
				sel, ok := ast.Unparen(e).(*ast.SelectorExpr)

				return ok && option(sel.Sel)
			})
		}
	}

	return found
}

func blank(e ast.Expr) bool {
	id, ok := e.(*ast.Ident)

	return ok && id.Name == "_"
}

// callee gives the function or method of httpclient that call calls.
func callee(pass *analysis.Pass, call *ast.CallExpr) *types.Func {
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != httpPath {
		return nil
	}

	return fn
}

// whole reports whether call's client is written whole from the package, with no option
// that may fail a refused request. It gives app when a function other than New starts the
// client, so that it has the options of the application's.
func whole(pass *analysis.Pass, call *ast.CallExpr) (app, ok bool) {
	for {
		fn := callee(pass, call)
		if fn == nil || slices.Contains(quiet, fn.Name()) {
			return false, false
		}
		if fn.Signature().Recv() == nil {
			return fn.Name() != "New", true
		}
		sel, isSelector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !isSelector || pass.TypesInfo.Selections[sel].Kind() != types.MethodVal {
			return false, false
		}
		if call, ok = ast.Unparen(sel.X).(*ast.CallExpr); !ok {
			return false, false
		}
	}
}

// read reports whether the function reads the error that e takes: it names it anywhere
// but in assignments to it or of it to _, or returns it by name.
func read(pass *analysis.Pass, fn ast.Node, results *ast.FieldList, e ast.Expr) bool {
	id, ok := e.(*ast.Ident)
	if !ok {
		return true
	}
	v := pass.TypesInfo.ObjectOf(id)
	if results != nil {
		for _, field := range results.List {
			for _, name := range field.Names {
				if pass.TypesInfo.Defs[name] == v {
					return true
				}
			}
		}
	}
	// ignored are the places that name v and read nothing.
	ignored := map[*ast.Ident]bool{}
	found := false
	ast.Inspect(fn, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if target, ok := lhs.(*ast.Ident); ok {
					ignored[target] = true
				}
				if n.Tok == token.ASSIGN && blank(lhs) && len(n.Lhs) == len(n.Rhs) {
					if source, ok := ast.Unparen(n.Rhs[i]).(*ast.Ident); ok {
						ignored[source] = true
					}
				}
			}
		case *ast.Ident:
			found = found || pass.TypesInfo.Uses[n] == v && !ignored[n]
		}

		return !found
	})

	return found
}

func report(pass *analysis.Pass, call *ast.CallExpr, method *types.Func) {
	name := method.Name()
	fix := "call EnsureSuccessful() before " + name
	if method.Signature().Recv() == nil {
		fix = "call httpclient.EnsureSuccessful()." + name + " instead"
	}
	pass.Reportf(call.Pos(), "a status such as 500 from this %s goes unnoticed, since the response is dropped and the error is nil for any status: %s", name, fix)
}

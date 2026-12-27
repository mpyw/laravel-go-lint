// Package removed finds the middleware that code takes out of an application's stacks, and
// the functions that change them.
package removed

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/program"
)

// The packages whose types a stack is read from.
const (
	laravelPath    = "go.laravel.com"
	MiddlewarePath = "go.laravel.com/middleware"
	webPath        = "go.laravel.com/web"
)

// settings are the fields of laravel.Middleware that aren't stacks. Setting one adds no
// middleware to a stack and takes none out, but for what Stateful says.
var settings = []string{"Tokens", "TokenPrefix", "StatefulAPI", "TrustedProxies", "TrustedHeaders"}

// Setting reports whether name is a field of laravel.Middleware that isn't a stack.
func Setting(name string) bool { return slices.Contains(settings, name) }

// Stateful reports whether id names the StatefulAPI of laravel.Middleware. It makes the
// framework run the last EncryptCookies, StartSession, and ValidateCSRFToken of the web stack
// for a request of a browser to an API route (api_auth.go:12-48).
func Stateful(info *types.Info, id *ast.Ident) bool {
	field, ok := info.Uses[id].(*types.Var)

	return ok && field.IsField() && field.Name() == "StatefulAPI" && field.Pkg().Path() == laravelPath
}

// A Set is the middleware that code takes out of an application's stacks, so that a
// default one may not be there, or, outside the functions of an application, adds to one.
type Set struct {
	Types []string
	// All is set when the middleware isn't known, or a stack is set.
	All bool
}

// Outside gives the middleware that a package takes out or adds outside of functions, which
// an application's options name. It reads no test.
func Outside(pass *analysis.Pass, functions []Function) *Set {
	var bodies []ast.Node
	for _, fn := range functions {
		bodies = append(bodies, fn.Body)
	}
	set := &Set{}
	for _, file := range pass.Files {
		if !strings.HasSuffix(pass.Fset.File(file.Pos()).Name(), "_test.go") {
			set.scan(pass, file, bodies, "Remove", "Replace", "Append", "Prepend")
		}
	}

	return set
}

// Inside gives the middleware that a function takes out.
func Inside(pass *analysis.Pass, fn Function) *Set {
	set := &Set{}
	set.scan(pass, fn.Body, nil, "Remove", "Replace")

	return set
}

// scan adds the middleware that code gives to methods of an application's stacks, but for
// the code of but.
func (set *Set) scan(pass *analysis.Pass, code ast.Node, but []ast.Node, methods ...string) {
	// called are the methods that a call names.
	called := map[ast.Expr]bool{}
	ast.Inspect(code, func(n ast.Node) bool {
		if slices.Contains(but, n) {
			return false
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			called[ast.Unparen(n.Fun)] = true
			set.All = set.All || lends(pass, n)
			if name, _, _ := Method(pass, n); !slices.Contains(methods, name) {
				break
			}
			for _, arg := range n.Args {
				t := pass.TypesInfo.TypeOf(arg)
				if types.IsInterface(t) || n.Ellipsis.IsValid() {
					set.All = true
				} else if kind := Named(t, MiddlewarePath); kind != "" && !slices.Contains(set.Types, kind) {
					set.Types = append(set.Types, kind)
				}
			}
		case *ast.SelectorExpr:
			// A method that is kept may be called with any middleware.
			if fn, ok := pass.TypesInfo.Uses[n.Sel].(*types.Func); ok && !called[n] && fn.Signature().Recv() != nil && stacks(fn.Signature().Recv().Type()) != "" {
				set.All = true
			}
		case *ast.AssignStmt:
			set.All = set.All || slices.ContainsFunc(n.Lhs, func(e ast.Expr) bool { return assigned(pass, e) })
		case *ast.RangeStmt:
			set.All = set.All || assigned(pass, n.Key) || assigned(pass, n.Value)
		}

		return true
	})
}

// stacks gives the name of t, or of what t points to, when it is a stack or holds those of an
// application.
func stacks(t types.Type) string {
	if name := Named(t, webPath); name == "Stack" {
		return name
	}
	if name := Named(t, laravelPath); name == "Middleware" {
		return name
	}

	return ""
}

// assigned reports whether target, which code assigns, is a stack or one of its middleware.
func assigned(pass *analysis.Pass, target ast.Expr) bool {
	if index, ok := ast.Unparen(target).(*ast.IndexExpr); ok {
		target = index.X
	}

	return target != nil && stacks(pass.TypesInfo.TypeOf(target)) != ""
}

// lends reports whether call gives a stack to code that knows it under another type, such as
// slices.Delete or copy, and may change it there.
func lends(pass *analysis.Pass, call *ast.CallExpr) bool {
	var signature *types.Signature
	if !pass.TypesInfo.Types[call.Fun].IsBuiltin() {
		signature, _ = pass.TypesInfo.TypeOf(call.Fun).Underlying().(*types.Signature)
	}
	if fn := typeutil.StaticCallee(pass.TypesInfo, call); fn != nil {
		signature = fn.Origin().Signature()
	}
	for i, arg := range call.Args {
		name := stacks(pass.TypesInfo.TypeOf(arg))
		if name == "" {
			continue
		}
		if signature == nil || stacks(signature.Params().At(min(i, signature.Params().Len()-1)).Type()) != name {
			return true
		}
	}

	return false
}

// Named gives the name of t, or of what t points to, when the package path declares it.
func Named(t types.Type, path string) string {
	if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
		t = pointer.Elem()
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != path {
		return ""
	}

	return n.Obj().Name()
}

// Method gives the method that call calls, when it is one of an application's stacks: with
// the field of the stack, or "" for every stack, or one that has another name.
func Method(pass *analysis.Pass, call *ast.CallExpr) (name, stack string, of ast.Expr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", "", nil
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil || fn.Signature().Recv() == nil {
		return "", "", nil
	}
	recv := fn.Signature().Recv().Type()
	if Named(recv, laravelPath) == "Middleware" {
		return fn.Name(), "", sel.X
	}
	if Named(recv, webPath) != "Stack" {
		return "", "", nil
	}
	field, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if !ok || Named(pass.TypesInfo.TypeOf(field.X), laravelPath) != "Middleware" {
		return fn.Name(), "", sel.X
	}

	return fn.Name(), field.Sel.Name, field.X
}

// A Function is one that an application's options name, with its parameter. Object is the
// function's own, or nil for a literal.
type Function struct {
	Object types.Object
	Body   *ast.BlockStmt
	Param  *ast.Ident
}

// Functions gives each function of the package that the Middleware option of an
// application names.
func Functions(pass *analysis.Pass, in *inspector.Inspector) []Function {
	declared := map[types.Object]*ast.FuncDecl{}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil {
				declared[pass.TypesInfo.Defs[fn.Name]] = fn
			}
		}
	}
	var found []Function
	add := func(key, value ast.Expr) {
		id, ok := key.(*ast.Ident)
		if !ok || program.Option(pass.TypesInfo, id) != "Middleware" {
			return
		}
		var object types.Object
		var typ *ast.FuncType
		var body *ast.BlockStmt
		switch value := ast.Unparen(value).(type) {
		case *ast.FuncLit:
			typ, body = value.Type, value.Body
		case *ast.Ident:
			object = pass.TypesInfo.Uses[value]
			if fn := declared[object]; fn != nil {
				typ, body = fn.Type, fn.Body
			}
		}
		if body == nil || len(typ.Params.List[0].Names) == 0 || slices.ContainsFunc(found, func(f Function) bool { return f.Body == body }) {
			return
		}
		found = append(found, Function{object, body, typ.Params.List[0].Names[0]})
	}
	for n := range in.PreorderSeq((*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)) {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			add(n.Key, n.Value)
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok && len(n.Lhs) == len(n.Rhs) {
					add(sel.Sel, n.Rhs[i])
				}
			}
		}
	}

	return found
}

// Repeats reports whether the code inside stack, the nodes around it, may run more than once
// or at another time, in a loop or in a function.
func Repeats(stack []ast.Node) bool {
	return slices.ContainsFunc(stack, func(n ast.Node) bool {
		switch n.(type) {
		case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit:
			return true
		}

		return false
	})
}

// Block gives the innermost node of stack that holds statements.
func Block(stack []ast.Node) ast.Node {
	for i := len(stack) - 1; ; i-- {
		switch stack[i].(type) {
		case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause:
			return stack[i]
		}
	}
}

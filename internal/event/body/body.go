// Package body reports a body of an email that is never sent. The framework renders a
// View over the HTML of the message, and renders a TextView only when the message has no
// Text. It says nothing.
package body

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"
)

const (
	mailPath         = "go.laravel.com/mail"
	notificationPath = "go.laravel.com/notification"
)

// Run reports each literal of mail.Message that the framework gets as it is written, and
// that has a body that it never sends.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	rebuilt := builtAgain(pass, in)
	for cur := range in.Root().Preorder((*ast.CompositeLit)(nil)) {
		lit := cur.Node().(*ast.CompositeLit)
		if !isNamed(pass.TypesInfo.TypeOf(lit), mailPath, "Message") || !handed(pass, cur, rebuilt) {
			continue
		}
		fields := map[string]ast.Expr{}
		for _, element := range lit.Elts {
			if pair, ok := element.(*ast.KeyValueExpr); ok {
				fields[pair.Key.(*ast.Ident).Name] = pair.Value
			}
		}
		if html, view := fields["HTML"], fields["View"]; given(pass, html) && view != nil && constantText(pass, view) != "" {
			pass.Reportf(html.Pos(), "this HTML is never sent, since View is set, and what the view renders replaces it: remove HTML, or View")
		}
		if textView, text := fields["TextView"], fields["Text"]; given(pass, textView) && text != nil && nonEmpty(pass, text) {
			pass.Reportf(textView.Pos(), "this TextView is never rendered, since Text is set, and is the plain-text body already: remove TextView, or Text")
		}
	}
}

// given reports whether a field has a value that may hold something: it is written, and
// isn't the constant "".
func given(pass *analysis.Pass, value ast.Expr) bool {
	if value == nil {
		return false
	}
	constantValue := pass.TypesInfo.Types[value].Value

	return constantValue == nil || constant.StringVal(constantValue) != ""
}

// constantText is the constant text of value, or "" when it has none.
func constantText(pass *analysis.Pass, value ast.Expr) string {
	if v := pass.TypesInfo.Types[value].Value; v != nil {
		return constant.StringVal(v)
	}

	return ""
}

// nonEmpty reports whether value is certain to hold some text: a constant that isn't
// empty, a sum with such a part, or a fmt.Sprintf whose format starts with text.
func nonEmpty(pass *analysis.Pass, value ast.Expr) bool {
	if constantText(pass, value) != "" {
		return true
	}
	switch value := ast.Unparen(value).(type) {
	case *ast.BinaryExpr:
		return value.Op == token.ADD && (nonEmpty(pass, value.X) || nonEmpty(pass, value.Y))
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(pass.TypesInfo, value)
		if fn == nil || fn.FullName() != "fmt.Sprintf" {
			return false
		}
		format := constantText(pass, value.Args[0])

		return format != "" && !strings.HasPrefix(format, "%")
	}

	return false
}

// handed reports whether the framework gets the literal at cur as it is written, with no
// code in between that can change it: the literal is returned by a Build method, or as
// a mail.Mailable, that the package doesn't build itself, is given to a function of the
// framework as one, or is the Mail of a notification.Messages, unless the package opens
// some mail.Mailable.
func handed(pass *analysis.Pass, cur inspector.Cursor, rebuilt func(types.Object) bool) bool {
	for {
		if _, ok := cur.Parent().Node().(*ast.ParenExpr); !ok {
			break
		}
		cur = cur.Parent()
	}
	lit := cur.Node()
	switch parent := cur.Parent().Node().(type) {
	case *ast.ReturnStmt:
		return returned(pass, cur, rebuilt)
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(pass.TypesInfo, parent)
		if fn == nil || !strings.HasPrefix(fn.Pkg().Path(), "go.laravel.com") {
			return false
		}
		signature := fn.Type().(*types.Signature)
		for i, arg := range parent.Args {
			if arg == lit && i < signature.Params().Len() && isNamed(signature.Params().At(i).Type(), mailPath, "Mailable") {
				return true
			}
		}
	case *ast.KeyValueExpr:
		key, ok := parent.Key.(*ast.Ident)
		if !ok || key.Name != "Mail" || parent.Value != lit {
			return false
		}

		return !rebuilt(nil) && isNamed(pass.TypesInfo.TypeOf(cur.Parent().Parent().Node().(ast.Expr)), notificationPath, "Messages")
	}

	return false
}

// returned reports whether the framework gets what the return statement that holds the
// literal at cur gives.
func returned(pass *analysis.Pass, cur inspector.Cursor, rebuilt func(types.Object) bool) bool {
	// A return statement is in a function, and the first that encloses it is its own.
	var outer inspector.Cursor
	for outer = range cur.Enclosing((*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)) {
		break
	}
	var signature *types.Signature
	var method types.Object
	switch fn := outer.Node().(type) {
	case *ast.FuncDecl:
		method = pass.TypesInfo.Defs[fn.Name]
		signature = method.Type().(*types.Signature)
	case *ast.FuncLit:
		signature = pass.TypesInfo.TypeOf(fn).(*types.Signature)
	}
	if signature.Results().Len() != 1 || rebuilt(method) {
		return false
	}
	if isNamed(signature.Results().At(0).Type(), mailPath, "Mailable") {
		return true
	}

	return method != nil && method.Name() == "Build" && builds(signature)
}

// builds reports whether signature is that of the Build method of a mail.Mailable.
func builds(signature *types.Signature) bool {
	params, results := signature.Params(), signature.Results()

	return signature.Recv() != nil && params.Len() == 1 && types.TypeString(params.At(0).Type(), nil) == "context.Context" &&
		results.Len() == 1 && isNamed(results.At(0).Type(), mailPath, "Message")
}

// builtAgain returns a function that reports whether the package may build what a function
// returns itself, and change the message before the framework gets it: it refers to that
// Build method, or it opens some mail.Mailable, which may be any. For nil, only the second
// counts. It opens one with a
// Build of an interface, as a mailable that wraps another does, or with a type assertion.
func builtAgain(pass *analysis.Pass, in *inspector.Inspector) func(types.Object) bool {
	used := map[types.Object]bool{}
	anyOf := false
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil), (*ast.TypeAssertExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			fn, ok := pass.TypesInfo.Uses[n.Sel].(*types.Func)
			if !ok || fn.Name() != "Build" || !builds(fn.Signature()) {
				return
			}
			used[fn.Origin()] = true
			anyOf = anyOf || types.IsInterface(fn.Signature().Recv().Type())
		case *ast.TypeAssertExpr:
			anyOf = anyOf || isNamed(pass.TypesInfo.TypeOf(n.X), mailPath, "Mailable")
		}
	})

	return func(method types.Object) bool { return anyOf || used[method] }
}

// isNamed reports whether t is the type name of the package at path.
func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path
}

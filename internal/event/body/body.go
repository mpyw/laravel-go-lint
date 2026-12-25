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
// code in between that can change it: the literal is returned by a Build method that the
// package doesn't call itself, or as a mail.Mailable, is given to a function of the
// framework as one, or is the Mail of a notification.Messages.
func handed(pass *analysis.Pass, cur inspector.Cursor, rebuilt map[types.Object]bool) bool {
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

		return isNamed(pass.TypesInfo.TypeOf(cur.Parent().Parent().Node().(ast.Expr)), notificationPath, "Messages")
	}

	return false
}

// returned reports whether the framework gets what the return statement that holds the
// literal at cur gives.
func returned(pass *analysis.Pass, cur inspector.Cursor, rebuilt map[types.Object]bool) bool {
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
	if signature.Results().Len() != 1 {
		return false
	}
	if isNamed(signature.Results().At(0).Type(), mailPath, "Mailable") {
		return true
	}

	return method != nil && signature.Recv() != nil && method.Name() == "Build" && !rebuilt[method]
}

// builtAgain holds the Build methods that the package refers to itself. What calls one
// may change the message before the framework gets it.
func builtAgain(pass *analysis.Pass, in *inspector.Inspector) map[types.Object]bool {
	used := map[types.Object]bool{}
	in.Preorder([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		if fn, ok := pass.TypesInfo.Uses[n.(*ast.SelectorExpr).Sel].(*types.Func); ok && fn.Name() == "Build" {
			used[fn.Origin()] = true
		}
	})

	return used
}

// isNamed reports whether t is the type name of the package at path.
func isNamed(t types.Type, path, name string) bool {
	named, ok := types.Unalias(t).(*types.Named)

	return ok && named.Obj().Name() == name && named.Obj().Pkg() != nil && named.Obj().Pkg().Path() == path
}

// Package formvar finds the variable that a call of web.Request reads a form into, and
// tells whether the program does more with it than read its fields. A check that says what
// a call leaves undone stays silent when it does, since the rest of the program may do it.
package formvar

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

// places are the places of the form among the arguments of the methods of web.Request that
// read one, or -1 when it is the type argument.
var places = map[string]int{
	"Bind": -1, "BindInto": 0, "JSON": -1, "JSONInto": 0,
	"Validate": -1, "ValidateInto": 0, "ValidateIn": -1, "ValidateIntoBag": 1, "Query": -1, "QueryInto": 0,
}

// placeOf is the place of the form among the arguments of call, or -1 when the call makes
// it. It reports false when call reads no form.
func placeOf(info *types.Info, call *ast.CallExpr) (int, bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return 0, false
	}
	place, ok := places[strings.TrimPrefix(fn.Origin().FullName(), "(*go.laravel.com/web.Request).")]

	return place, ok
}

// Vars are the variables of a package that are used other than by their fields.
type Vars struct {
	info  *types.Info
	given map[types.Object]bool
}

// New reads the package.
func New(pass *analysis.Pass) Vars {
	v := Vars{pass.TypesInfo, map[types.Object]bool{}}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if obj, ok := pass.TypesInfo.Uses[n.(*ast.Ident)].(*types.Var); ok && push && !v.reads(stack) {
			v.given[obj] = true
		}

		return true
	})

	return v
}

// reads reports whether the last node of stack, a variable, is used there for one of its
// fields, is assigned, or is the form that a call of web.Request reads into.
func (v Vars) reads(stack []ast.Node) bool {
	at := len(stack) - 1
	for {
		if _, ok := stack[at-1].(*ast.ParenExpr); !ok {
			break
		}
		at--
	}
	node := stack[at]
	switch parent := stack[at-1].(type) {
	case *ast.SelectorExpr:
		selection := v.info.Selections[parent]

		return selection != nil && selection.Kind() == types.FieldVal
	case *ast.AssignStmt:
		for _, left := range parent.Lhs {
			if left == node {
				return true
			}
		}
	case *ast.UnaryExpr:
		call, ok := stack[at-2].(*ast.CallExpr)
		if !ok || parent.Op != token.AND {
			return false
		}
		place, ok := placeOf(v.info, call)

		return ok && place >= 0 && entry.Args(v.info, call)[place] == parent
	}

	return false
}

// Kept reports whether the form of the call that ends stack, one that reads a form, stays
// where the call puts it: it is thrown away, or it is in a variable of a function that only
// its fields are read of.
func (v Vars) Kept(stack []ast.Node) bool {
	call := stack[len(stack)-1].(*ast.CallExpr)
	var name ast.Expr
	if place, _ := placeOf(v.info, call); place >= 0 {
		address, ok := ast.Unparen(entry.Args(v.info, call)[place]).(*ast.UnaryExpr)
		if !ok || address.Op != token.AND {
			return false
		}
		name = address.X
	} else {
		switch parent := stack[len(stack)-2].(type) {
		case *ast.ExprStmt:
			return true
		case *ast.AssignStmt:
			name = parent.Lhs[0]
		case *ast.ValueSpec:
			name = parent.Names[0]
		default:
			return false
		}
	}
	ident, ok := ast.Unparen(name).(*ast.Ident)
	if !ok {
		return false
	}
	if ident.Name == "_" {
		return true
	}
	obj := v.info.ObjectOf(ident)

	return !v.given[obj] && declaredIn(obj, stack)
}

// declaredIn reports whether obj is declared in the body of a function of stack, so that it
// is no parameter, result, or package's variable.
func declaredIn(obj types.Object, stack []ast.Node) bool {
	for _, n := range stack {
		var body *ast.BlockStmt
		switch n := n.(type) {
		case *ast.FuncDecl:
			body = n.Body
		case *ast.FuncLit:
			body = n.Body
		default:
			continue
		}
		if body.Pos() <= obj.Pos() && obj.Pos() < body.End() {
			return true
		}
	}

	return false
}

// Package held reports a session value that is read as a type that the session never
// holds. The framework says nothing: the assertion gives a zero value, or the comparison
// is false. Line numbers are those of go.laravel.com v0.5.0.
//
// Each function that puts a value in a session keeps what JSON reads back of it
// (jsonCopy, session/session.go:228), and a stored session is read from JSON. So Get
// gives a string, a float64, a bool, an []any, a map[string]any, or nil. Value decodes
// that into the type that it is asked for (:161).
package held

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/json/decode"
	"github.com/mpyw/laravel-go-lint/internal/json/encode"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

const session = "(*go.laravel.com/session.Session)."

// Run reports each assertion and comparison of a session value that can't hold.
func Run(pass *analysis.Pass) {
	r := reader{pass: pass, variables: map[*types.Var]*ast.CallExpr{}, asserted: map[*types.Var]int{}}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.AssignStmt)(nil), (*ast.TypeAssertExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.AssignStmt:
			r.define(n)
		case *ast.TypeAssertExpr:
			if v := r.variable(n.X); v != nil {
				r.asserted[v]++
			}
		}
	})
	in.Preorder([]ast.Node{(*ast.TypeAssertExpr)(nil), (*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.TypeAssertExpr:
			// A type switch names the types that its author isn't sure of.
			if n.Type != nil {
				r.check(n, n.X, pass.TypesInfo.TypeOf(n.Type), "this assertion always fails")
			}
		case *ast.BinaryExpr:
			switch n.Op {
			case token.EQL:
				r.compare(n, "this comparison is always false")
			case token.NEQ:
				r.compare(n, "this comparison is always true")
			}
		}
	})
}

type reader struct {
	pass *analysis.Pass
	// variables are those that start with a session value, each with the call that reads
	// it.
	variables map[*types.Var]*ast.CallExpr
	// asserted counts the assertions and the type switches on a variable. With several,
	// each is a guess, and one of the others may hold.
	asserted map[*types.Var]int
}

// define notes a variable that assign makes of a session value.
func (r reader) define(assign *ast.AssignStmt) {
	if assign.Tok != token.DEFINE || len(assign.Rhs) != 1 {
		return
	}
	call := r.read(assign.Rhs[0])
	if call == nil {
		return
	}
	// The value is the first of the results of OldInput.
	if v, ok := r.pass.TypesInfo.Defs[assign.Lhs[0].(*ast.Ident)].(*types.Var); ok {
		r.variables[v] = call
	}
}

// read is e as a call that gives a session value as an any, or nil.
func (r reader) read(e ast.Expr) *ast.CallExpr {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return nil
	}
	if fn := typeutil.StaticCallee(r.pass.TypesInfo, call); fn != nil {
		switch fn.FullName() {
		case session + "Get", session + "OldInput":
			return call
		}
	}

	return nil
}

// variable is the variable that e names, or nil.
func (r reader) variable(e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := r.pass.TypesInfo.Uses[id].(*types.Var)

	return v
}

// source is the call that reads the session value e, itself or through a variable that
// nothing changes.
func (r reader) source(e ast.Expr) *ast.CallExpr {
	v := r.variable(e)
	call := r.variables[v]
	if call == nil {
		return r.read(e)
	}
	if r.asserted[v] > 1 || slices.ContainsFunc(r.pass.Files, func(file *ast.File) bool { return variable.Changed(r.pass.TypesInfo, file, v) }) {
		return nil
	}

	return call
}

func (r reader) compare(n *ast.BinaryExpr, what string) {
	r.check(n, n.X, r.pass.TypesInfo.TypeOf(n.Y), what)
	r.check(n, n.Y, r.pass.TypesInfo.TypeOf(n.X), what)
}

// check reports at when value is a session value, which is never a t.
func (r reader) check(at ast.Node, value ast.Expr, t types.Type, what string) {
	if holds(t) {
		return
	}
	call := r.source(value)
	if call == nil {
		return
	}
	name := types.TypeString(t, func(pkg *types.Package) string {
		if pkg == r.pass.Pkg {
			return ""
		}

		return pkg.Name()
	})
	words := what + ", since a session "
	if encode.Find(t) != nil {
		// The value can't be there, so no other way to read it helps.
		r.pass.ReportRangef(at, "%s", words+"can't hold "+typename.WithArticle(name)+", on which Put panics")

		return
	}
	if as := form(t); as != "" {
		words += "gives back " + as + ", not " + typename.WithArticle(name)
	} else {
		words += "never gives back " + typename.WithArticle(name)
	}
	get := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if get.Sel.Name == "Get" && r.pass.TypesInfo.Types[get.X].IsValue() && returns(t, map[types.Type]bool{}) {
		words += ": read it with " + types.ExprString(get.X) + ".Value[" + name + "](" + types.ExprString(call.Args[0]) + ")"
	}
	r.pass.ReportRangef(at, "%s", words)
}

// form is what a session gives back for a t, or "" when that isn't certain.
func form(t types.Type) string {
	if encode.Itself(t) {
		return ""
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsString != 0:
			return "a string"
		case u.Info()&types.IsBoolean != 0:
			return "a bool"
		case u.Info()&(types.IsInteger|types.IsFloat) != 0:
			return "a float64"
		}
	case *types.Slice:
		// A list of bytes is a string in JSON.
		if basic, ok := u.Elem().Underlying().(*types.Basic); !ok || basic.Kind() != types.Uint8 {
			return "a []any"
		}
	case *types.Map, *types.Struct:
		return "a map[string]any"
	}

	return ""
}

// holds reports whether a session value may be a t: one of the types that
// json.Unmarshal gives an any, or an interface, since a comparison with one holds when
// both are nil. A type parameter may stand for one of them, and its underlying type is
// an interface too.
func holds(t types.Type) bool {
	switch u := types.Unalias(t).(type) {
	case *types.Basic:
		switch u.Kind() {
		case types.String, types.Float64, types.Bool, types.UntypedNil:
			return true
		}
	case *types.Slice:
		return mayBe(u.Elem(), types.NewInterfaceType(nil, nil))
	case *types.Map:
		return mayBe(u.Key(), types.Typ[types.String]) && mayBe(u.Elem(), types.NewInterfaceType(nil, nil))
	}

	return types.IsInterface(t)
}

// mayBe reports whether t is want, or a type parameter, which may stand for it.
func mayBe(t, want types.Type) bool {
	_, param := types.Unalias(t).(*types.TypeParam)

	return param || types.Identical(t, want)
}

// returns reports whether Value gives back a t that was put in the session as it was.
func returns(t types.Type, seen map[types.Type]bool) bool {
	if seen[t] {
		return true
	}
	seen[t] = true
	if encode.Find(t) != nil {
		return false
	}
	if encode.Itself(t) || decode.Itself(t) {
		return encode.Itself(t) && decode.Itself(t)
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		return u.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
	case *types.Slice:
		return returns(u.Elem(), seen)
	case *types.Map:
		return types.Identical(u.Key(), types.Typ[types.String]) && returns(u.Elem(), seen)
	case *types.Struct:
		for i := range u.NumFields() {
			if field := u.Field(i); !field.Exported() || field.Embedded() || reflect.StructTag(u.Tag(i)).Get("json") == "-" || !returns(field.Type(), seen) {
				return false
			}
		}

		return true
	}

	return false
}

// Package root tells whether a context is certain to have no application of
// go.laravel.com, from where it starts.
package root

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// starts are the functions that give a context without any value. T, B, and F
// of testing get their method from common. The context that laraveltest gives is
// that of its Client, and it leaves the test's as it is.
var starts = map[string]bool{
	"context.Background":        true,
	"context.TODO":              true,
	"(*testing.common).Context": true,
	"(testing.TB).Context":      true,
}

// wrappers are the functions of the standard library that give the context of
// their first argument with something added, as the first of their results. None
// can add an application, whose key only the framework has.
var wrappers = map[string]bool{
	"context.WithCancel":        true,
	"context.WithCancelCause":   true,
	"context.WithDeadline":      true,
	"context.WithDeadlineCause": true,
	"context.WithTimeout":       true,
	"context.WithTimeoutCause":  true,
	"context.WithValue":         true,
	"context.WithoutCancel":     true,
	"os/signal.NotifyContext":   true,
}

// Roots tells where the contexts of a package start.
type Roots struct {
	pass *analysis.Pass
	bare map[*types.Var]bool
}

// New returns the Roots of the package of pass.
func New(pass *analysis.Pass) *Roots {
	return &Roots{pass, map[*types.Var]bool{}}
}

// Bare reports whether e is certain to be a context without an application: a
// start, one in wrappers, or a variable that is given one and never changes.
func (r *Roots) Bare(e ast.Expr) bool {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		v, ok := r.pass.TypesInfo.Uses[e].(*types.Var)

		return ok && r.variable(v)
	case *ast.CallExpr:
		// TB is an interface, so its method has no static callee.
		fn, ok := typeutil.Callee(r.pass.TypesInfo, e).(*types.Func)

		return ok && (starts[fn.FullName()] || wrappers[fn.FullName()] && r.Bare(e.Args[0]))
	}

	return false
}

func (r *Roots) variable(v *types.Var) bool {
	bare, known := r.bare[v]
	if !known {
		where := r.reach(v)
		value := given(r.pass.TypesInfo, where, v)
		bare = value != nil && !changed(r.pass.TypesInfo, where, v) && r.Bare(value)
		r.bare[v] = bare
	}

	return bare
}

// reach is the code that can name v: a function's declaration, or the whole
// package. It is nil when another package may assign v.
func (r *Roots) reach(v *types.Var) []ast.Node {
	shared := v.Parent() == r.pass.Pkg.Scope()
	if shared && v.Exported() {
		return nil
	}
	var nodes []ast.Node
	for _, f := range r.pass.Files {
		for _, decl := range f.Decls {
			if shared || decl.Pos() <= v.Pos() && v.Pos() < decl.End() {
				nodes = append(nodes, decl)
			}
		}
	}

	return nodes
}

// given returns the expression that v is declared with, or nil. The first of a
// call's results is given by the call.
func given(info *types.Info, where []ast.Node, v *types.Var) ast.Expr {
	var value ast.Expr
	declare := func(id ast.Expr, i int, values []ast.Expr) {
		if id, ok := id.(*ast.Ident); ok && info.Defs[id] == v && i < len(values) {
			value = values[i]
		}
	}
	for _, n := range where {
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.AssignStmt:
				for i, id := range n.Lhs {
					declare(id, i, n.Rhs)
				}
			case *ast.ValueSpec:
				for i, id := range n.Names {
					declare(id, i, n.Values)
				}
			}

			return value == nil
		})
	}

	return value
}

func changed(info *types.Info, where []ast.Node, v *types.Var) bool {
	for _, n := range where {
		if variable.Changed(info, n, v) {
			return true
		}
	}

	return false
}

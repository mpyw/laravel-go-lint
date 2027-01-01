// Package receiver tells whether the value that a method of go.laravel.com is
// called on is certain to have no application of its own, from where it starts.
package receiver

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/ended"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/root"
	"github.com/mpyw/laravel-go-lint/internal/appcontext/table"
)

// needy are the methods that need the application on some receiver.
var needy = func() map[string]bool {
	methods := map[string]bool{}
	for _, receiver := range table.Unbound {
		for name := range receiver.Needs {
			methods[name] = true
		}
	}

	return methods
}()

// Receivers tells where the receivers of a package start.
type Receivers struct {
	pass  *analysis.Pass
	roots *root.Roots
}

// New returns the Receivers of the package of pass.
func New(pass *analysis.Pass, roots *root.Roots) *Receivers {
	return &Receivers{pass, roots}
}

// Needs is the name that the panic of a call gives, when the call needs the
// application in its context since what it is called on has none: a receiver, or
// a function that one of the framework returned, as laravel.Once does. Why is a hint, for a call whose code doesn't
// show what name means, or "".
func (r *Receivers) Needs(call *ast.CallExpr) (name, why string, ok bool) {
	fn := typeutil.StaticCallee(r.pass.TypesInfo, call)
	if fn == nil {
		made, isCall := r.value(call.Fun).(*ast.CallExpr)
		if !isCall {
			return "", "", false
		}
		fn = typeutil.StaticCallee(r.pass.TypesInfo, made)
		if fn == nil {
			return "", "", false
		}
		name, ok = table.Returned[fn.FullName()]
		if id, isVariable := ast.Unparen(call.Fun).(*ast.Ident); isVariable {
			why = ended.Name(fn) + " made " + id.Name
		} else if maker := ended.Name(fn); maker != name {
			why = maker + " made this function"
		}

		return name, why, ok
	}
	if !needy[fn.FullName()] {
		return "", "", false
	}
	state := r.state(calledOn(call))
	name, ok = table.Unbound[state].Needs[fn.FullName()]
	if state == "go.laravel.com/model.Query" && name == table.Query {
		why = "model.Query makes " + name
	}

	return name, why, ok
}

// value is the expression that gives e its value: e, or the one that a variable
// keeps.
func (r *Receivers) value(e ast.Expr) ast.Expr {
	e = ast.Unparen(e)
	id, ok := e.(*ast.Ident)
	if !ok {
		return e
	}
	v, ok := r.pass.TypesInfo.Uses[id].(*types.Var)
	if !ok {
		return nil
	}

	return ast.Unparen(r.roots.Kept(v))
}

// calledOn is what the method of a call is called on, or nil. For a function of a
// package it is the package's name, and for a method expression, such as
// (*db.Query).Count(q, ctx), the type, and state knows neither.
func calledOn(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		return sel.X
	}

	return nil
}

// state is the name in table.Unbound of the receiver that e is, or "" when it
// may have an application.
func (r *Receivers) state(e ast.Expr) string {
	call, ok := r.value(e).(*ast.CallExpr)
	if !ok {
		return ""
	}
	fn := typeutil.StaticCallee(r.pass.TypesInfo, call)
	if fn == nil {
		return ""
	}
	if name, ok := table.Starts[fn.FullName()]; ok {
		return name
	}
	if name, ok := table.Named[fn.FullName()]; ok && r.named(call) {
		return name
	}

	return table.Unbound[r.state(calledOn(call))].Gives[fn.FullName()]
}

// named reports whether each argument is a constant string that isn't empty.
func (r *Receivers) named(call *ast.CallExpr) bool {
	for _, arg := range call.Args {
		if value := r.pass.TypesInfo.Types[arg].Value; value == nil || constant.StringVal(value) == "" {
			return false
		}
	}

	return true
}

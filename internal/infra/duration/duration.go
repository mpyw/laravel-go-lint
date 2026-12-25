// Package duration reports a constant without a unit that a function or a field of the
// framework takes as a time.Duration, such as the 60 of cache.Put(ctx, key, v, 60). It
// is 60 nanoseconds, and nothing says so. Laravel for PHP counts seconds in the same
// places.
package duration

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/infra/lock"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

const (
	framework = "go.laravel.com"
	typeName  = "time.Duration"
)

// Run reports each such constant of a package, but for those of its tests.
func Run(pass *analysis.Pass) {
	r := reader{pass: pass}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		if dispatch.InTest(pass, n.Pos()) {
			return
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			r.call(n)
		case *ast.CompositeLit:
			for _, element := range n.Elts {
				if entry, ok := element.(*ast.KeyValueExpr); ok {
					r.field(entry.Key, entry.Value)
				}
			}
		case *ast.AssignStmt:
			if len(n.Lhs) == len(n.Rhs) {
				for i, value := range n.Rhs {
					r.field(n.Lhs[i], value)
				}
			}
		}
	})
}

type reader struct {
	pass *analysis.Pass
	// idle are the calls of cache.Lock whose lifetime nothing reads, once one was asked for.
	idle map[*ast.CallExpr]bool
}

// ours reports whether the framework declares obj.
func ours(obj types.Object) bool {
	return obj.Pkg() != nil && (obj.Pkg().Path() == framework || strings.HasPrefix(obj.Pkg().Path(), framework+"/"))
}

// call reports the durations that call gives a function or a method of the framework.
func (r *reader) call(call *ast.CallExpr) {
	fn, ok := typeutil.Callee(r.pass.TypesInfo, call).(*types.Func)
	if !ok || !ours(fn) {
		return
	}
	signature := r.pass.TypesInfo.TypeOf(call.Fun).(*types.Signature)
	params := signature.Params()
	name := fn.Name()
	if fn.Signature().Recv() == nil {
		name = fn.Pkg().Name() + "." + name
	}
	for i, arg := range call.Args {
		// The last parameter takes the rest, as a list.
		param := params.At(min(i, params.Len()-1)).Type()
		if takes(param) && !r.unread(call, arg) {
			r.report(name, arg)
		}
	}
}

// unread reports whether arg is the lifetime of a lock that nobody takes for it.
func (r *reader) unread(call *ast.CallExpr, arg ast.Expr) bool {
	if !lock.IsNew(r.pass, call) || short(r.pass.TypesInfo, arg) == 0 {
		return false
	}
	if r.idle == nil {
		r.idle = lock.Idle(r.pass)
	}

	return r.idle[call]
}

// field reports value when name is a field of the framework that takes a duration.
func (r *reader) field(name, value ast.Expr) {
	id, _ := name.(*ast.Ident)
	if selector, ok := ast.Unparen(name).(*ast.SelectorExpr); ok {
		id = selector.Sel
	}
	// Any other precision than those of a database stops the boot.
	if v, ok := r.pass.TypesInfo.Uses[id].(*types.Var); ok && v.IsField() && ours(v) && takes(v.Type()) && v.Name() != "TimePrecision" {
		r.report(v.Name(), value)
	}
}

// takes reports whether t is a time.Duration, or a list of them.
func takes(t types.Type) bool {
	spelled := jobtype.Spell(t)

	return spelled == typeName || spelled == "[]"+typeName
}

// report reports e, or each element of a list that it is.
func (r *reader) report(name string, e ast.Expr) {
	if lit, ok := ast.Unparen(e).(*ast.CompositeLit); ok {
		for _, element := range lit.Elts {
			if entry, ok := element.(*ast.KeyValueExpr); ok {
				element = entry.Value
			}
			r.report(name, element)
		}

		return
	}
	if d := short(r.pass.TypesInfo, e); d > 0 {
		r.pass.ReportRangef(e, "%s gets a duration of %s, since a number without a unit is in nanoseconds: multiply it by its unit, such as time.Second", name, d)
	}
}

const (
	// deliberate is the least number that may be meant in nanoseconds.
	deliberate = time.Millisecond
	// day is the seconds of a day, and years a bit more than three years of them, for a
	// number such as that of 30 days, which is more than deliberate.
	day   = 24 * 60 * 60
	years = 100_000_000
)

// short is the constant e when it has no unit and can't be meant in nanoseconds, or 0.
// One that names a time.Duration has a unit, as 5*time.Second does.
func short(info *types.Info, e ast.Expr) time.Duration {
	value := info.Types[e].Value
	if value == nil {
		return 0
	}
	unit := false
	ast.Inspect(e, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		constant, ok := info.Uses[id].(*types.Const)
		unit = unit || ok && jobtype.Spell(constant.Type()) == typeName

		return true
	})
	n, _ := constant.Int64Val(constant.ToInt(value))
	if unit || n <= 0 || time.Duration(n) >= deliberate && (n > years || n%day != 0) {
		return 0
	}

	return time.Duration(n)
}

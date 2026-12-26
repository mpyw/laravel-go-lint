// Package duration reports a constant without a unit that a function or a field of the
// framework takes as a time.Duration, such as the 60 of cache.Put(ctx, key, v, 60). It
// is 60 nanoseconds, and nothing says so. Laravel for PHP takes such a number for seconds,
// minutes, or milliseconds, by the place.
package duration

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/infra/lock"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
				// The key of a map is a value, which may be a field too.
				if entry, ok := element.(*ast.KeyValueExpr); ok {
					if key, ok := entry.Key.(*ast.Ident); ok {
						r.field(key, entry.Value)
					}
				}
			}
		case *ast.AssignStmt:
			// Others, such as *=, take a number of times.
			if len(n.Lhs) == len(n.Rhs) && (n.Tok == token.ASSIGN || n.Tok == token.ADD_ASSIGN || n.Tok == token.SUB_ASSIGN) {
				for i, value := range n.Rhs {
					if selector, ok := ast.Unparen(n.Lhs[i]).(*ast.SelectorExpr); ok {
						r.field(selector.Sel, value)
					}
				}
			}
		}
	})
}

type reader struct {
	pass *analysis.Pass
	// idle are the calls of cache.Lock whose lifetime nothing reads, once one was asked for.
	idle map[*ast.CallExpr]bool
	// constants has the value of each constant that the package declares, once one was asked
	// for.
	constants map[types.Object]ast.Expr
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
	if !lock.IsNew(r.pass, call) || r.short(arg) == 0 {
		return false
	}
	if r.idle == nil {
		r.idle = lock.Idle(r.pass)
	}

	return r.idle[call]
}

// field reports value when name is a field of the framework that takes a duration.
func (r *reader) field(name *ast.Ident, value ast.Expr) {
	// Any other precision than those of a database stops the boot.
	if v, ok := r.pass.TypesInfo.Uses[name].(*types.Var); ok && v.IsField() && ours(v) && takes(v.Type()) && v.Name() != "TimePrecision" {
		r.report(v.Name(), value)
	}
}

// takes reports whether t is a time.Duration, or a list of them.
func takes(t types.Type) bool {
	spelled := typename.Of(t)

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
	if d := r.short(e); d > 0 {
		unit := "nanoseconds"
		if d == 1 {
			unit = "nanosecond"
		}
		r.pass.ReportRangef(e, "%s gets %d %s, since the number has no unit: write its unit, as in %s*time.Second", name, d.Nanoseconds(), unit, factor(e))
	}
}

// factor is the code of e as a factor.
func factor(e ast.Expr) string {
	code := types.ExprString(ast.Unparen(e))
	if _, ok := ast.Unparen(e).(*ast.BinaryExpr); ok {
		return "(" + code + ")"
	}

	return code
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
func (r *reader) short(e ast.Expr) time.Duration {
	value := r.pass.TypesInfo.Types[e].Value
	if value == nil {
		return 0
	}
	n, _ := constant.Int64Val(constant.ToInt(value))
	if n <= 0 || time.Duration(n) >= deliberate && (n > years || n%day != 0) || r.hasUnit(e) {
		return 0
	}

	return time.Duration(n)
}

// hasUnit reports whether the constant e may be made with a unit, as 5*time.Second is. A
// constant that it names is read where the package declares it. One of another package has
// a unit unless it has no type, which a time.Duration, or what is converted from one, has.
func (r *reader) hasUnit(e ast.Expr) bool {
	found := false
	ast.Inspect(e, func(n ast.Node) bool {
		id, _ := n.(*ast.Ident)
		if named, ok := r.pass.TypesInfo.Uses[id].(*types.Const); ok {
			if value := r.declared(named); value != nil {
				found = found || r.hasUnit(value)
			} else if basic, ok := named.Type().(*types.Basic); !ok || basic.Info()&types.IsUntyped == 0 {
				found = true
			}
		}

		return !found
	})

	return found
}

// declared is the value that the package declares the constant c with, or nil when it
// declares it without one, as a line of an iota is, or not at all.
func (r *reader) declared(c *types.Const) ast.Expr {
	if r.constants == nil {
		r.constants = map[types.Object]ast.Expr{}
		in := r.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
		in.Preorder([]ast.Node{(*ast.ValueSpec)(nil)}, func(n ast.Node) {
			spec := n.(*ast.ValueSpec)
			for i, value := range spec.Values {
				if i < len(spec.Names) {
					r.constants[r.pass.TypesInfo.Defs[spec.Names[i]]] = value
				}
			}
		})
	}

	return r.constants[c]
}

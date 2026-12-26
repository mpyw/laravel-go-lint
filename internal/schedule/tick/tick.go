// Package tick reads the laravel.Tick literals of one list, and reports
// the problem that laravel.New gives each, in the framework's words. It is
// the Go side of proof/LaravelGoLint/Schedule/Tick.lean: it follows
// checkTicks (ticks.go:129-152) over the list, tracks what it can't read,
// and reports only what it knows is a tick's first problem.
package tick

import (
	"fmt"
	"go/ast"
	"go/types"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/schedule/boot"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const pkgPath = "go.laravel.com"

// The framework's words (ticks.go:136-148), which
// TestTickMessagesAreTheFrameworks reads from its source. format is without
// the "laravel: " that names the package, as every area's reports are.
const (
	format       = "the tick %q %s"
	noName       = "has no name: give it one, such as flush-view-counts"
	sameName     = "has the name of another tick: give each a name of its own"
	noRun        = "has no Run function"
	noEvery      = "needs an interval longer than zero in Every"
	jitterFormat = "has a jitter of %s, which must be shorter than its interval of %s"
)

// Run reports each tick that laravel.New rejects, in the two lists it
// joins and checks (laravel.go:587-588): the Ticks of a laravel.Options
// literal that a function returns, or that is given to laravel.New or
// laravel.Run, and the ticks that a Register function gives to
// Registrar.Ticks. Other code may change an Options literal held anywhere
// else before laravel.New reads it.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.ReturnStmt)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		var values []ast.Expr
		switch n := n.(type) {
		case *ast.ReturnStmt:
			values = n.Results
		case *ast.CallExpr:
			if fn := typeutil.StaticCallee(pass.TypesInfo, n); fn != nil && (typename.Function(fn) == pkgPath+".New" || typename.Function(fn) == pkgPath+".Run") {
				values = n.Args
			}
		}
		for _, e := range values {
			if lit, ok := ast.Unparen(e).(*ast.CompositeLit); ok && boot.IsNamed(pass.TypesInfo.TypeOf(lit), pkgPath, "Options") {
				check(pass, elements(fields(pass.TypesInfo, lit)["Ticks"]))
			}
		}
	})
	boot.Calls(pass, registrarParam, func(r *types.Var, call *ast.CallExpr) {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Ticks" {
			return
		}
		if id, ok := ast.Unparen(sel.X).(*ast.Ident); !ok || pass.TypesInfo.Uses[id] != r {
			return
		}
		if call.Ellipsis.IsValid() {
			check(pass, elements(call.Args[0]))
		} else {
			check(pass, call.Args)
		}
	})
}

// registrarParam is the registrar parameter of a function shaped
// func(*laravel.Registrar) error, the shape of Package.Register and
// Options.Register, or nil. laravel.New calls those, then checks the
// ticks they registered.
func registrarParam(sig *types.Signature) *types.Var {
	params, results := sig.Params(), sig.Results()
	if params.Len() != 1 || !boot.IsPointerTo(params.At(0).Type(), pkgPath, "Registrar") ||
		results.Len() != 1 || !types.Identical(results.At(0).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}

	return params.At(0)
}

// elements are the ticks of the slice literal e, or nil when e isn't one.
// One with an index, as in 1: {...}, isn't a literal to check, so it is a
// tick that check can't read.
func elements(e ast.Expr) []ast.Expr {
	if lit, ok := ast.Unparen(e).(*ast.CompositeLit); ok {
		return lit.Elts
	}

	return nil
}

// fields are the values that the struct literal lit gives, by field.
func fields(info *types.Info, lit *ast.CompositeLit) map[string]ast.Expr {
	values := map[string]ast.Expr{}
	for i, e := range lit.Elts {
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			values[kv.Key.(*ast.Ident).Name] = kv.Value
		} else {
			values[info.TypeOf(lit).Underlying().(*types.Struct).Field(i).Name()] = e
		}
	}

	return values
}

// check reports the ticks of a list that checkTicks rejects. It is
// Tick.analyze.
//
// It takes the ticks of every other list as having other names, since
// laravel.New joins the lists of all packages, and of every call in one.
// When one has the tick's name, laravel.New says that first, and the
// report is what it says once the name is changed.
func check(pass *analysis.Pass, ticks []ast.Expr) {
	before := names{seen: map[string]bool{}}
	for _, e := range ticks {
		lit, ok := ast.Unparen(e).(*ast.CompositeLit)
		if !ok {
			before.unread = true
			continue
		}
		t := tick{pass.TypesInfo, fields(pass.TypesInfo, lit)}
		name, ok := value(t, "Name", boot.String)
		if !ok {
			before.unread = true
			continue
		}
		if field, problem := t.problem(name, before); problem != "" {
			at := e
			if v, ok := t.fields[field]; ok {
				at = v
			}
			pass.ReportRangef(at, format, name, problem)
		}
		// A name counts though its tick has a problem (ticks.go:146).
		before.seen[name] = true
	}
}

// names are the names of the ticks before one in its list.
type names struct {
	seen map[string]bool
	// unread is whether one is a name the analyzer can't read.
	unread bool
}

// A tick is a laravel.Tick literal, with the values it gives by field.
type tick struct {
	info   *types.Info
	fields map[string]ast.Expr
}

// problem is the first problem that checkTicks finds with the tick, and
// the field it is in, or "" when there is none, or when the analyzer can't
// tell which is first. It is Tick.guess.
func (t tick) problem(name string, before names) (field, problem string) {
	switch {
	case name == "":
		return "Name", noName
	case before.seen[name]:
		return "Name", sameName
	case before.unread:
		return "", ""
	}
	runs, ok := value(t, "Run", isFunc)
	if !ok {
		return "", ""
	}
	if !runs {
		return "Run", noRun
	}
	every, ok := value(t, "Every", boot.Int)
	if !ok {
		return "", ""
	}
	if every <= 0 {
		return "Every", noEvery
	}
	jitter, ok := value(t, "Jitter", boot.Int)
	if !ok || 0 <= jitter && jitter < every {
		return "", ""
	}

	return "Jitter", fmt.Sprintf(jitterFormat, time.Duration(jitter), time.Duration(every))
}

// value reads a field of the tick, which is its zero value when the
// literal leaves it out.
func value[T any](t tick, field string, read func(*types.Info, ast.Expr) (T, bool)) (T, bool) {
	e, ok := t.fields[field]
	if !ok {
		var zero T

		return zero, true
	}

	return read(t.info, e)
}

// isFunc reports whether e is a function, or nil. ok is false when it can
// be either, as a variable or a call can.
func isFunc(info *types.Info, e ast.Expr) (runs, ok bool) {
	e = ast.Unparen(e)
	if info.Types[e].IsNil() {
		return false, true
	}
	if _, ok := e.(*ast.FuncLit); ok {
		return true, true
	}
	id, _ := e.(*ast.Ident)
	if sel, ok := e.(*ast.SelectorExpr); ok {
		id = sel.Sel
	}
	_, fn := info.Uses[id].(*types.Func)

	return fn, fn
}

// Package entry finds the calls that give go.laravel.com a form's type, and
// reports the validation.Sometimes in it that such a call panics on.
package entry

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const request = "(*go.laravel.com/web.Request)."

// A point is how a function takes a form, and walks its type.
type point struct {
	// target is the place of the pointer to the form in the arguments, or
	// -1 when the form is the function's type argument.
	target int
	// structOnly is whether the function first refuses a form that isn't a
	// struct, in other words.
	structOnly bool
	// schema is whether the walk is checkSchema, which looks for other
	// problems too, and not dot.CheckSometimes.
	schema bool
}

// points are the exported functions that walk a form's type before they read
// any input. TestPointsAreTheFrameworks reads the framework's source for them.
// The walk is the first thing that each does with a form that isn't nil, but
// validation.Validate first resolves the field pointers of the rules it is
// given.
//
// validation.For walks no type: it only resolves the field pointers that it
// is given. (validation.Validator).Validate takes its form in an Input,
// which isn't read.
var points = map[string]point{
	request + "Bind":                     {-1, false, false},
	request + "BindInto":                 {0, false, false},
	request + "Validate":                 {-1, true, false},
	request + "ValidateInto":             {0, true, false},
	request + "ValidateIn":               {-1, true, false},
	request + "ValidateIntoBag":          {1, true, false},
	request + "Query":                    {-1, true, false},
	request + "QueryInto":                {0, true, false},
	"go.laravel.com/validation.Validate": {1, true, true},
}

// Run reports each misplaced Sometimes in a form that a call gives, once: at
// the field declared with it, when this package declares the field, and
// otherwise at the first call that meets it. Without a field, as for
// []validation.Sometimes[string], the form's type itself has the mistake.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	fields := map[*types.Var]bool{}
	var forms typeutil.Map
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil {
			return
		}
		p, ok := points[fn.Origin().FullName()]
		if !ok {
			return
		}
		t := p.form(pass.TypesInfo, call)
		if t == nil {
			return
		}
		walk := form.Bound
		if p.schema {
			walk = form.Validated
		}
		m := walk(t)
		if m == nil || !schema.TypeSpellable(m.Type) {
			return
		}
		var at analysis.Range = call
		if f := m.Field; f != nil {
			if fields[f.Origin()] {
				return
			}
			fields[f.Origin()] = true
			if f.Pkg() == pass.Pkg {
				at = field{f}
			}
		} else if forms.Set(t, true) != nil {
			return
		}
		pass.ReportRangef(at, "%s can only be used as a direct struct field", schema.TypeString(m.Type))
	})
}

// Args returns the arguments of call, without the receiver, which comes first
// in a method expression, as in (*web.Request).BindInto(r, &form).
func Args(info *types.Info, call *ast.CallExpr) []ast.Expr {
	if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && info.Selections[sel] != nil && info.Selections[sel].Kind() == types.MethodExpr {
		return call.Args[1:]
	}

	return call.Args
}

// form returns the type of the form that call gives, or nil when it isn't
// known, or when the framework refuses it before it walks it.
func (p point) form(info *types.Info, call *ast.CallExpr) types.Type {
	var t types.Type
	fun := ast.Unparen(call.Fun)
	if p.target < 0 {
		// No argument has the type, so the call names it.
		t = info.TypeOf(fun.(*ast.IndexExpr).Index)
	} else {
		args := Args(info, call)
		// The arguments may be one call of several results.
		if p.target >= len(args) {
			return nil
		}
		pointer, ok := info.TypeOf(args[p.target]).Underlying().(*types.Pointer)
		if !ok {
			return nil
		}
		t = pointer.Elem()
	}
	if _, ok := t.Underlying().(*types.Struct); p.structOnly && !ok {
		return nil
	}

	return t
}

// A field is the range of a struct field's name.
type field struct{ v *types.Var }

func (f field) Pos() token.Pos { return f.v.Pos() }
func (f field) End() token.Pos { return f.v.Pos() + token.Pos(len(f.v.Name())) }

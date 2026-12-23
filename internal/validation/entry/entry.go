// Package entry finds the calls that give go.laravel.com a form's type, and
// reports the validation.Sometimes, or the Rules method, in it that such a
// call panics on.
package entry

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const request = "(*go.laravel.com/web.Request)."

// A walk is which of the framework's walks of a form's type a function makes.
type walk int

const (
	// binds is dot.CheckSometimes alone. The function takes a form of any type.
	// The others first refuse one that isn't a struct, in other words.
	binds walk = iota
	// requests is dot.CheckSometimes, then checkSchema for web.Request.
	requests
	// validates is checkSchema alone.
	validates
)

// A point is how a function takes a form, and walks its type.
type point struct {
	// target is the place of the pointer to the form in the arguments, or
	// -1 when the form is the function's type argument. The rules that the
	// call gives for the form, if any, come after it.
	target int
	walk   walk
}

// points are the exported functions that walk a form's type before they read
// any rule. TestPointsAreTheFrameworks reads the framework's source for them.
// dot.CheckSometimes is the first thing that each of web.Request's does with a
// form that isn't nil. checkSchema comes once the request is authorized and its
// input is read. Both functions that call it first resolve the field pointers
// of the rules they are given.
//
// validation.For walks no type: it only resolves the field pointers that it
// is given. (validation.Validator).Validate takes its form in an Input,
// which isn't read.
var points = map[string]point{
	request + "Bind":                     {-1, binds},
	request + "BindInto":                 {0, binds},
	request + "Validate":                 {-1, requests},
	request + "ValidateInto":             {0, requests},
	request + "ValidateIn":               {-1, requests},
	request + "ValidateIntoBag":          {1, requests},
	request + "Query":                    {-1, requests},
	request + "QueryInto":                {0, requests},
	"go.laravel.com/validation.Validate": {1, validates},
}

// Run reports each problem of a form that a call gives, once. A Rules method
// is reported at its name, when this package declares it. Otherwise the report
// is at the field declared with the Sometimes, or with the method's struct,
// when this package declares the field, and else at the first call that meets
// it. Without a field, as for []validation.Sometimes[string], the form's type
// itself has the mistake. A Rules method that takes the request is right for
// web.Request, so the first call that gives the form to validation.Validate is
// reported.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	// The methods and fields that are reported.
	reported := map[types.Object]bool{}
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
		found := p.problem(pass.TypesInfo, call, t)
		if found == nil {
			return
		}
		words := found.Words()
		if words == "" {
			return
		}
		var mistake types.Object
		switch {
		case found.OfCall():
		case found.Rules != nil:
			mistake = found.Rules.Origin()
		case found.Field != nil:
			mistake = found.Field.Origin()
		}
		if mistake == nil && forms.Set(t, true) != nil || reported[mistake] {
			return
		}
		reported[mistake] = mistake != nil
		var at analysis.Range = call
		switch {
		case mistake == nil:
		case found.Rules != nil && found.Rules.Pkg() == pass.Pkg:
			at = name{found.Rules}
		case found.Field != nil && found.Field.Pkg() == pass.Pkg:
			at = name{found.Field}
		}
		pass.ReportRangef(at, "%s", words)
	})
}

// problem returns the problem that call panics on in the form t, or nil.
func (p point) problem(info *types.Info, call *ast.CallExpr, t types.Type) *form.Problem {
	// The rules may be in a list, as in rules..., which may be empty. Then the
	// form's own Rules method is read, or not.
	unsure := call.Ellipsis.IsValid()
	given := p.target >= 0 && len(Args(info, call)) > p.target+1 && !unsure
	var found *form.Problem
	switch p.walk {
	case binds:
		return form.Bound(t)
	case requests:
		found = form.Requested(t, given)
	case validates:
		found = form.Validated(t, given)
	}
	if unsure && found != nil && found.Rules != nil && types.Identical(found.Type, t) {
		return nil
	}

	return found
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
	if _, ok := t.Underlying().(*types.Struct); p.walk != binds && !ok {
		return nil
	}

	return t
}

// A name is the range of an object's name where it is declared.
type name struct{ of types.Object }

func (n name) Pos() token.Pos { return n.of.Pos() }
func (n name) End() token.Pos { return n.of.Pos() + token.Pos(len(n.of.Name())) }

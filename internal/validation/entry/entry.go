// Package entry finds the calls that give go.laravel.com a form's type, and
// reports what is in it that such a call panics on, such as a misplaced
// validation.Sometimes.
package entry

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const request = "(*go.laravel.com/web.Request)."

// A walk is which of the framework's walks of a form's type a function makes.
type walk int

const (
	// binds is dot.CheckSometimes, then checkBindSchema. The function takes a
	// form of any type. The others first refuse one that isn't a struct, in other
	// words.
	binds walk = iota
	// requests is binds, then checkAuthorizeSchema, then checkSchema for
	// web.Request.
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

// A Given is what a call gives a function that walks a form's type.
type Given struct {
	// Function is the function's full name.
	Function string
	// Form is the function's type argument, the form's type, or the argument that
	// points to the form, when Pointer is set.
	Form    ast.Expr
	Pointer bool

	call  *ast.CallExpr
	point point
}

// Of reads call. It reports false when call names no such function, or gives
// its arguments as one call of several results.
func Of(info *types.Info, call *ast.CallExpr) (Given, bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return Given{}, false
	}
	name := typename.Function(fn.Origin())
	p, ok := points[name]
	if !ok {
		return Given{}, false
	}
	if p.target < 0 {
		// No argument has the type, so the call names it.
		return Given{name, ast.Unparen(call.Fun).(*ast.IndexExpr).Index, false, call, p}, true
	}
	if _, several := info.TypeOf(call.Args[0]).(*types.Tuple); several {
		return Given{}, false
	}

	return Given{name, Args(info, call)[p.target], true, call, p}, true
}

// Run reports each problem of a form that a call gives and that reports takes,
// once: at the closest of its places that this package declares, and else at the
// first call that meets it. Without a place, as for
// []validation.Sometimes[string], the form's type itself has the mistake, or the
// call does, as one that gives validation.Validate a form whose Rules method
// takes the request. Then the first such call for each form is reported. A
// mistake of another package that this one brings into its forms in two places
// is reported at both.
func Run(pass *analysis.Pass, reports func(*form.Problem) bool) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	// The places that are reported, or the closest one of a problem that this
	// package has no place of.
	reported := map[types.Object]bool{}
	var forms typeutil.Map
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		g, ok := Of(pass.TypesInfo, call)
		if !ok {
			return
		}
		t := g.form(pass.TypesInfo)
		if t == nil {
			return
		}
		found := g.problem(pass.TypesInfo, t)
		if found == nil || !reports(found) {
			return
		}
		words := hint.Add(found.Words(), found.Hint(pass), g.fill(found), aroundHint(pass, found))
		if words == "" {
			return
		}
		var at analysis.Range = call
		var mistake types.Object
		if i := slices.IndexFunc(found.Places, func(o types.Object) bool { return o.Pkg() == pass.Pkg }); i >= 0 {
			mistake = found.Places[i]
			at = name{mistake}
		} else if len(found.Places) > 0 {
			mistake = found.Places[0]
		}
		if mistake == nil && forms.Set(t, true) != nil || reported[mistake] {
			return
		}
		reported[mistake] = mistake != nil
		pass.ReportRangef(at, "%s", words)
	})
}

// filling are the methods of web.Request that take a form, for each that makes one.
var filling = map[string]string{
	request + "Validate":   "ValidateInto",
	request + "ValidateIn": "ValidateIntoBag",
	request + "Query":      "QueryInto",
}

// fill is the hint for an interface that is nil in a form that the function makes itself,
// so that nothing in the call can set it. It is "" for any other problem or call.
func (g Given) fill(p *form.Problem) string {
	name := p.NilInterface()
	if name == "" || g.Pointer {
		return ""
	}

	return "the call makes a form whose " + name + " is nil: fill one yourself, and give it to " + filling[g.Function]
}

// aroundHint says how to declare a field with a misplaced Sometimes, or is empty when p
// is another problem, or when the user can't change the field.
func aroundHint(pass *analysis.Pass, p *form.Problem) string {
	field, whole := p.Around()
	if field == nil || !hint.Ours(pass, field.Pkg()) {
		return ""
	}
	t := types.TypeString(whole, (*types.Package).Name)
	if field.Embedded() {
		return "give the field a name, as in Name " + t
	}

	return "declare " + field.Name() + " as " + t
}

// problem returns the problem that the call panics on in the form t, or nil.
func (g Given) problem(info *types.Info, t types.Type) *form.Problem {
	// The rules may be in a list, as in rules..., which may be empty. Then the
	// form's own Rules method is read, or not.
	unsure := g.call.Ellipsis.IsValid()
	given := g.Pointer && len(Args(info, g.call)) > g.point.target+1 && !unsure
	var found *form.Problem
	switch g.point.walk {
	case binds:
		return form.Bound(t)
	case requests:
		found = form.Requested(t, given, g.fresh(info))
	case validates:
		found = form.Validated(t, given)
	}
	if unsure && found != nil && found.Rules != nil && types.Identical(found.Type, t) {
		return nil
	}

	return found
}

// fresh reports whether the call shows that the form is a new one, so that all in
// it is zero: the function makes the form, or is given &T{} or new(T).
func (g Given) fresh(info *types.Info) bool {
	switch arg := ast.Unparen(g.Form).(type) {
	case *ast.UnaryExpr:
		form, ok := ast.Unparen(arg.X).(*ast.CompositeLit)

		return ok && len(form.Elts) == 0
	case *ast.CallExpr:
		// new is the only builtin that gives a pointer to a form.
		return info.Types[arg.Fun].IsBuiltin() && info.Types[arg.Args[0]].IsType()
	}

	return !g.Pointer
}

// Args returns the arguments of call, without the receiver, which comes first
// in a method expression, as in (*web.Request).BindInto(r, &form).
func Args(info *types.Info, call *ast.CallExpr) []ast.Expr {
	fun := ast.Unparen(call.Fun)
	// A method expression may have a type argument, as (*routing.Channels).Private[User].
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = index.X
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok && info.Selections[sel] != nil && info.Selections[sel].Kind() == types.MethodExpr {
		return call.Args[1:]
	}

	return call.Args
}

// form returns the type of the form, or nil when it isn't known, or when the
// framework refuses it before it walks it.
func (g Given) form(info *types.Info) types.Type {
	t := info.TypeOf(g.Form)
	if g.Pointer {
		pointer, ok := t.Underlying().(*types.Pointer)
		if !ok {
			return nil
		}
		t = pointer.Elem()
	}
	if _, ok := t.Underlying().(*types.Struct); g.point.walk != binds && !ok {
		return nil
	}

	return t
}

// A name is the range of an object's name where it is declared.
type name struct{ of types.Object }

func (n name) Pos() token.Pos { return n.of.Pos() }
func (n name) End() token.Pos { return n.of.Pos() + token.Pos(len(n.of.Name())) }

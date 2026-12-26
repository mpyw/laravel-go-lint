// The rules of forms say whether an upload's name may be looked up before the
// code of a handler runs, so they are a part of the check of upload.go, and join
// its namespace.
//
//declscope:namespace upload

package upload

import (
	"go/ast"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const (
	validationPath = "go.laravel.com/validation"
	rulePath       = validationPath + "/rule"
)

// Looked is the fact of a form's Rules method, which runs before a handler has
// the form (web/validate.go:819, validation/structs.go:594). Only a form that
// holds an upload has one. An Authorize method runs before the form has its
// input (web/validate.go:119), so it sees no name.
type Looked struct {
	// Fields are the names of the fields with an upload whose name the method may
	// look up: those with a rule that isn't the framework's, and those that it
	// reads. They are all of the form's when the method can't be read.
	Fields []string
}

// AFact marks Looked as a fact.
func (*Looked) AFact() {}

// Forms finds the uploads whose names a form's rules may look up.
var Forms = &analysis.Analyzer{
	Name:       "laraveluploads",
	Doc:        "find the uploads of forms whose names a rule may look up, on a disk or in a table",
	FactTypes:  []analysis.Fact{(*Looked)(nil)},
	ResultType: reflect.TypeFor[*forms](),
	Run: func(pass *analysis.Pass) (any, error) {
		found := &forms{fields: map[*types.Var]bool{}, methods: map[*types.Func]*Looked{}}
		for _, file := range pass.Files {
			found.unsure = lookups(pass.TypesInfo, file, nil, found.fields) || found.unsure
			for _, decl := range file.Decls {
				method, ok := decl.(*ast.FuncDecl)
				if !ok || method.Recv == nil || method.Body == nil || method.Name.Name != "Rules" {
					continue
				}
				fn := pass.TypesInfo.Defs[method.Name].(*types.Func)
				if !holds(fn.Signature().Recv().Type(), true) {
					continue
				}
				fields := map[*types.Var]bool{}
				lookups(pass.TypesInfo, method.Body, fn.Signature().Recv(), fields)
				fact := &Looked{}
				for field := range fields {
					fact.Fields = append(fact.Fields, field.Name())
				}
				slices.Sort(fact.Fields)
				pass.ExportObjectFact(fn, fact)
			}
		}
		for _, f := range pass.AllObjectFacts() {
			looked := f.Fact.(*Looked)
			found.methods[f.Object.(*types.Func)] = looked
			found.some = found.some || len(looked.Fields) > 0
		}
		found.some = found.some || len(found.fields) > 0

		return found, nil
	},
}

// forms are the uploads whose names the rules of forms may look up.
type forms struct {
	// fields are those that this package gives such a rule, in a method or a call.
	fields map[*types.Var]bool
	// methods are the facts of this package and its imports.
	methods map[*types.Func]*Looked
	// some is whether there is any such upload, and unsure whether this package
	// has a rule for one that can't be told.
	some, unsure bool
}

// lookups adds to fields those whose uploads the code of root may look up by
// name, as rules do. When root is the body of a form's method, recv is its
// receiver, and what the method does with it counts too. It reports whether a
// rule is of an upload whose field the code doesn't show.
func lookups(info *types.Info, root ast.Node, recv *types.Var, fields map[*types.Var]bool) (unsure bool) {
	mark := func(field *types.Var) {
		fields[field.Origin()] = true
		mayHold(field.Type(), fields)
	}
	// reads marks each field with an upload that code reads, but for those of shown.
	reads := func(n ast.Node, shown map[ast.Expr]bool) {
		selector, _ := n.(*ast.SelectorExpr)
		if selection := info.Selections[selector]; selection != nil && selection.Kind() == types.FieldVal && !shown[selector] && holds(selection.Type(), true) {
			mark(selection.Obj().(*types.Var))
		}
	}
	// shown are the parts of the pointers that rules are given to, and the
	// receiver where it names a field, or the form of a call.
	shown := map[ast.Expr]bool{}
	ast.Inspect(root, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			target, given := rulesOf(info, call)
			if target != nil {
				shown[ast.Unparen(target)] = true
				if slices.ContainsFunc(given, func(e ast.Expr) bool { return !fieldRules(info, e) }) {
					mayHold(info.TypeOf(target), fields)
				}
			}
			if fn := typeutil.StaticCallee(info, call); fn != nil && fn.FullName() == rulePath+".Field" {
				field := pointed(info, call.Args[0], shown)
				if holds(info.TypeOf(call.Args[0]), true) && slices.ContainsFunc(call.Args[1:], func(e ast.Expr) bool { return !builtin(info, e) }) {
					if field == nil {
						unsure = true
					} else {
						mark(field)
					}
				}
				for _, e := range call.Args[1:] {
					ast.Inspect(e, func(n ast.Node) bool {
						reads(n, nil)

						return true
					})
				}
			}
		}
		if recv == nil {
			return true
		}
		reads(n, shown)
		switch n := n.(type) {
		case *ast.SelectorExpr:
			if selection := info.Selections[n]; selection != nil && selection.Kind() == types.FieldVal {
				shown[ast.Unparen(n.X)] = true
			}
		case *ast.Ident:
			if info.Uses[n] == recv && !shown[n] {
				mayHold(recv.Type(), fields)
			}
		}
		// Rules that validation.For didn't build here may be any.
		if e, ok := n.(ast.Expr); ok && info.Types[e].IsValue() && typename.Is(info.TypeOf(e), validationPath+".Rules") && !readable(info, e) {
			mayHold(recv.Type(), fields)
		}

		return true
	})

	return unsure
}

// readable reports whether an expression of type validation.Rules is a variable
// of a function, whose value is seen to where it is set, no rules at all, or
// what validation.For gives.
func readable(info *types.Info, e ast.Expr) bool {
	switch e := e.(type) {
	case *ast.Ident:
		return info.Uses[e].Parent() != info.Uses[e].Pkg().Scope()
	case *ast.ParenExpr, *ast.CompositeLit:
		return true
	case *ast.CallExpr:
		target, _ := rulesOf(info, e)

		return target != nil
	}

	return false
}

// rulesOf returns the form that a call is given with rules for its fields, as
// validation.For and web.Request's ValidateInto are, and those rules. It
// returns nil for another call.
func rulesOf(info *types.Info, call *ast.CallExpr) (ast.Expr, []ast.Expr) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || !laravelPackage(fn.Pkg().Path()) || !fn.Signature().Variadic() {
		return nil, nil
	}
	params := fn.Signature().Params()
	last := params.Len() - 1
	// The arguments may be one call of several results.
	if !typename.Is(params.At(last).Type(), "[]"+validationPath+".FieldRules") || last == 0 || len(call.Args) < last {
		return nil, nil
	}

	return call.Args[last-1], call.Args[last:]
}

// fieldRules reports whether e is a call of rule.Field, with or without its
// Label and Invalid.
func fieldRules(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != rulePath {
		return false
	}
	if selector, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil {
		return fieldRules(info, selector.X)
	}

	return true
}

// pointed returns the field that e, such as &f.Avatar, points to, or nil, and
// adds the parts of e to shown.
func pointed(info *types.Info, e ast.Expr, shown map[ast.Expr]bool) *types.Var {
	address, ok := ast.Unparen(e).(*ast.UnaryExpr)
	if !ok {
		return nil
	}
	var field *types.Var
	for e = ast.Unparen(address.X); ; {
		selector, ok := e.(*ast.SelectorExpr)
		if !ok || info.Selections[selector] == nil {
			return field
		}
		if field == nil {
			field = info.Selections[selector].Obj().(*types.Var)
		}
		shown[selector] = true
		e = ast.Unparen(selector.X)
	}
}

// builtin reports whether e is a rule of the framework's package rule, given
// no function and no rule from elsewhere. None of those looks a file up. A
// conversion to rule.Func isn't one.
func builtin(info *types.Info, e ast.Expr) bool {
	e = ast.Unparen(e)
	var name *ast.Ident
	switch e := e.(type) {
	case *ast.Ident:
		name = e
	case *ast.SelectorExpr:
		name = e.Sel
	case *ast.CallExpr:
		fn := typeutil.StaticCallee(info, e)
		if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != rulePath || e.Ellipsis.IsValid() {
			return false
		}
		if selector, ok := ast.Unparen(e.Fun).(*ast.SelectorExpr); ok && fn.Signature().Recv() != nil && !builtin(info, selector.X) {
			return false
		}

		return !slices.ContainsFunc(e.Args, func(arg ast.Expr) bool { return checks(info.TypeOf(arg)) && !builtin(info, arg) })
	}
	v, ok := info.Uses[name].(*types.Var)

	return ok && v.Pkg().Path() == rulePath
}

// checks reports whether a value of t may be a rule, or is a function.
func checks(t types.Type) bool {
	if _, function := t.Underlying().(*types.Signature); function {
		return true
	}
	method, _, _ := types.LookupFieldOrMethod(t, true, nil, "Validate")

	return method != nil
}

// mayHold adds the fields that lead to an upload from t.
func mayHold(t types.Type, fields map[*types.Var]bool) {
	if !holds(t, true) {
		return
	}
	switch t := t.Underlying().(type) {
	case *types.Pointer:
		mayHold(t.Elem(), fields)
	case *types.Slice:
		mayHold(t.Elem(), fields)
	case *types.Map:
		mayHold(t.Elem(), fields)
	case *types.Array:
		mayHold(t.Elem(), fields)
	case *types.Struct:
		for field := range t.Fields() {
			if !fields[field.Origin()] && holds(field.Type(), true) {
				fields[field.Origin()] = true
				mayHold(field.Type(), fields)
			}
		}
	}
}

// ruled reports whether the rules of a form may have looked up the upload whose
// name e is, before the code here has it.
func (f *function) ruled(e ast.Expr) bool {
	found := f.forms.unsure
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if v := f.variable(n); v != nil && f.values[v] != nil {
				found = found || f.ruled(f.values[v])
			}
		case *ast.SelectorExpr:
			if f.isName(n) {
				found = found || f.lookedUp(n.X)

				return false
			}
		}

		return !found
	})

	return found
}

// lookedUp reports whether the rules of a form may have looked up the upload e. An
// upload that no field here holds, such as a parameter, may be of any form.
func (f *function) lookedUp(e ast.Expr) bool {
	var fields []*types.Var
	var holders []types.Type
	for depth := 0; depth <= deep; {
		switch at := ast.Unparen(e).(type) {
		case *ast.StarExpr:
			e = at.X

			continue
		case *ast.IndexExpr:
			e = at.X

			continue
		case *ast.Ident:
			if v := f.variable(at); v != nil && f.values[v] != nil {
				e = f.values[v]
				depth++

				continue
			}
		case *ast.SelectorExpr:
			if selection := f.info.Selections[at]; selection != nil && selection.Kind() == types.FieldVal {
				t := selection.Recv()
				// The way leads through the structs that are embedded.
				for _, i := range selection.Index() {
					if p, ok := t.Underlying().(*types.Pointer); ok {
						t = p.Elem()
					}
					holders = append(holders, t)
					field := t.Underlying().(*types.Struct).Field(i)
					fields = append(fields, field.Origin())
					t = field.Type()
				}
				e = at.X

				continue
			}
		}

		break
	}
	if len(fields) == 0 {
		return f.forms.some
	}

	return slices.ContainsFunc(fields, func(field *types.Var) bool { return f.forms.fields[field] }) ||
		slices.ContainsFunc(holders, func(t types.Type) bool { return f.forms.lookUp(t, fields) })
}

// lookUp reports whether the Rules method of the form t may look up one of
// fields. One that has no fact is of a package that wasn't read.
func (f *forms) lookUp(t types.Type, fields []*types.Var) bool {
	selection := types.NewMethodSet(types.NewPointer(t)).Lookup(nil, "Rules")
	if selection == nil {
		return false
	}
	method := selection.Obj().(*types.Func).Origin()
	looked := f.methods[method]
	if looked == nil {
		return holds(method.Signature().Recv().Type(), true)
	}

	return slices.ContainsFunc(fields, func(field *types.Var) bool { return slices.Contains(looked.Fields, field.Name()) })
}

// Package unasked reports the calls of web.Request that read a form with an Authorize or a
// Rules method and never run it, such as r.Bind[UpdatePost](), so that everyone may send
// the form, or send anything in it.
//
// Bind and BindInto check the types alone, and call no method of the form
// (web/bind.go:96-110, with validate false at web/validate.go:809). JSON and JSONInto
// unmarshal the body and no more (web/body.go:95-125). Line numbers are those of
// go.laravel.com v0.5.0.
//
// A form that is saved as a draft may break its rules, when what publishes it validates it.
// That may be in any package that can use the form's type. So what each package reads and
// validates is a fact, and the report on such a form's rules is in the program, package
// main, which has all the others below it.
package unasked

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/formvar"
	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

const request = "(*go.laravel.com/web.Request)."

// asking gives, for each method of web.Request that reads the body into a form and runs no
// method of it, the one that runs its Authorize and its Rules.
var asking = map[string]string{
	"Bind":     "Validate",
	"BindInto": "ValidateInto",
	"JSON":     "Validate",
	"JSONInto": "ValidateInto",
}

const (
	authorizeWords = "Request.%s never runs the Authorize method of %s, since it only reads the input: call Request.%s, which runs the method before it reads the input"
	rulesWords     = "Request.%s%s never runs the Rules method of %s, since it only reads the input: call Request.%s, which reads the input and runs the method"
)

// A Fact is what a package, and all those that it imports, do with forms that have rules. A
// driver gives a package only the facts of its direct imports, so each has the rest too.
type Fact struct {
	// Any is whether one of them may validate any form.
	Any bool
	// Application is whether one of them makes one, with a laravel.Options.
	Application bool
	// Validated are the keys of the forms that they validate, and Inside those of the forms
	// in them, whose rules run then too.
	Validated, Inside []string
	// Reads are the calls that only read a form that another package can use.
	Reads []Read
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Read is a call that reads a form and never runs its rules.
type Read struct {
	// Package is the path of the package that has the call, Place the call's file and line,
	// Method what it calls, and Form the type in words.
	Package, Place, Method, Form string
	// Inside are the keys of the form, first, and of the forms in it.
	Inside []string
	at     analysis.Range
}

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelunasked",
	Doc:        "find the forms that packages read without their Authorize or Rules method, and those that they validate",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[program.Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
}

// Run reports each call that reads a form whose Authorize method, or else Rules method, the
// framework would run if the call validated the form. It is silent when the package may run
// the Authorize method another way, or any package of the program the Rules method.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(program.Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports program.Reports) {
	if program.Framework(pass.Pkg) {
		return nil
	}
	var fact Fact
	for _, f := range program.Facts(pass) {
		below := f.Fact.(*Fact)
		fact.Any = fact.Any || below.Any
		fact.Application = fact.Application || below.Application
		fact.Validated = append(fact.Validated, below.Validated...)
		fact.Inside = append(fact.Inside, below.Inside...)
		fact.Reads = append(fact.Reads, below.Reads...)
	}
	report := func(at analysis.Range, words string, args ...any) {
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf(words, args...)})
	}
	if usesFramework(pass.TypesInfo) {
		found := readPackage(pass, &fact)
		for _, f := range found.unauthorized {
			report(f.call, authorizeWords, f.name, schema.TypeString(f.form), asking[f.name])
		}
		// To tell which types are usable walks each exported one, and few packages need it.
		if len(found.unruled) > 0 {
			usable := usableElsewhere(pass.Pkg)
			for _, r := range found.unruled {
				if slices.ContainsFunc(r.Inside, usable) {
					fact.Reads = append(fact.Reads, r)
				} else if !fact.validates(r) {
					report(r.at, rulesWords, r.Method, "", r.Form, asking[r.Method])
				}
			}
		}
	}
	slices.Sort(fact.Validated)
	slices.Sort(fact.Inside)
	fact.Validated, fact.Inside = slices.Compact(fact.Validated), slices.Compact(fact.Inside)
	slices.SortFunc(fact.Reads, func(a, b Read) int { return strings.Compare(a.Place, b.Place) })
	// Two imports may know of one call.
	fact.Reads = slices.CompactFunc(fact.Reads, func(a, b Read) bool { return a.Place == b.Place })
	if fact.Any || fact.Application || len(fact.Inside)+len(fact.Reads) > 0 {
		pass.ExportPackageFact(&fact)
	}
	main := program.Main(pass.Pkg)
	if main == nil || !fact.Application {
		return reports
	}
	for _, r := range fact.Reads {
		switch {
		case fact.validates(r):
		case r.Package == pass.Pkg.Path():
			report(r.at, rulesWords, r.Method, "", r.Form, asking[r.Method])
		case hint.Ours(pass, types.NewPackage(r.Package, "")):
			report(main, rulesWords, r.Method, " at "+r.Place, r.Form, asking[r.Method])
		}
	}

	return reports
}

// validates reports whether the packages may run the rules of a form of the type that r
// reads: they validate it, one that it is in, or one in it.
func (f *Fact) validates(r Read) bool {
	return f.Any || slices.Contains(f.Inside, r.Inside[0]) || slices.ContainsFunc(r.Inside, func(key string) bool { return slices.Contains(f.Validated, key) })
}

// usesFramework reports whether a package names anything of the framework, or a Rules method.
// One that doesn't has nothing to read, which saves the time to look.
func usesFramework(info *types.Info) bool {
	for _, obj := range info.Uses {
		if program.Framework(obj.Pkg()) || obj.Name() == "Rules" {
			return true
		}
	}

	return false
}

// usableElsewhere tells of the key of a form whether another package can use the type: it is
// of another package, or an exported name of this one leads to it. None can import a command.
func usableElsewhere(pkg *types.Package) func(key string) bool {
	exported := map[string]bool{}
	for _, name := range pkg.Scope().Names() {
		if token.IsExported(name) && pkg.Name() != "main" {
			for _, key := range inside(pkg.Scope().Lookup(name).Type(), true) {
				exported[key] = true
			}
		}
	}

	return func(key string) bool { return exported[key] || !strings.HasPrefix(key, pkg.Path()+" ") }
}

// key names a type for each package. The types that a generic one makes have one key.
func key(t *types.Named) string {
	obj := t.Origin().Obj()
	if obj.Pkg() == nil {
		return obj.Name()
	}
	name := obj.Pkg().Path() + " " + obj.Name()
	if obj.Parent() != obj.Pkg().Scope() {
		name += fmt.Sprint(" ", obj.Pos())
	}

	return name
}

// inside gives the keys of the types with a Rules method that a value of type t has in it, t
// before the others, or that a function of type t takes or gives. With methods, those that
// the exported methods of each type take or give count too: code that has a value can call
// them.
func inside(t types.Type, methods bool) (keys []string) {
	seen := map[string]bool{}
	var walk func(t types.Type)
	walk = func(t types.Type) {
		switch t := types.Unalias(t).(type) {
		case *types.Named:
			for arg := range t.TypeArgs().Types() {
				walk(arg)
			}
			name := key(t)
			// The types of the framework hold no form but for their type arguments.
			if seen[name] || program.Framework(t.Obj().Pkg()) {
				return
			}
			seen[name] = true
			if hasRules(t) {
				keys = append(keys, name)
			}
			walk(t.Underlying())
			if methods {
				for _, sel := range typeutil.IntuitiveMethodSet(t, nil) {
					if sel.Obj().Exported() {
						walk(sel.Type())
					}
				}
			}
		case *types.Struct:
			for f := range t.Fields() {
				walk(f.Type())
			}
		case *types.Signature:
			for v := range t.Params().Variables() {
				walk(v.Type())
			}
			for v := range t.Results().Variables() {
				walk(v.Type())
			}
		case interface{ Elem() types.Type }:
			walk(t.Elem())
		}
	}
	walk(t)

	return keys
}

// findings are the calls of a package that read a form without its Authorize method, and
// without its Rules method.
type findings struct {
	unauthorized []finding
	unruled      []Read
}

// readPackage finds the calls of a package that only read a form, and adds to fact what the
// package validates.
func readPackage(pass *analysis.Pass, fact *Fact) (result findings) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var found []finding
	var validated typeutil.Map
	// any is whether a call may validate any form.
	any := false
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		inTest := strings.HasSuffix(pass.Fset.File(n.Pos()).Name(), "_test.go")
		if literal, ok := n.(*ast.CompositeLit); ok {
			fact.Application = fact.Application || !inTest && len(literal.Elts) > 0 && typename.Is(pass.TypesInfo.TypeOf(literal), "go.laravel.com.Options")
			return true
		}
		name, _, t := formvar.Of(pass.TypesInfo, n.(*ast.CallExpr))
		switch {
		case name == "":
		case asking[name] == "" && (t == nil || schema.HasTypeParam(t)):
			any = true
		case asking[name] == "":
			validated.Set(t, true)
		case t == nil:
		case inTest || inMiddleware(pass.TypesInfo, stack):
		case hasAuthorize(t):
			found = append(found, finding{n.(*ast.CallExpr), name, t, "Authorize", slices.Clone(stack)})
		case hasRules(t):
			found = append(found, finding{n.(*ast.CallExpr), name, t, "Rules", slices.Clone(stack)})
		}

		return true
	})
	any = validatesLater(pass.TypesInfo, in, &validated) || any
	// checked are the types that validation.Validate is given, which runs their Rules.
	checked, anyChecked := checkedForms(pass.TypesInfo, in)
	used, ruled := uses(pass.TypesInfo, "Rules")
	fact.Any = fact.Any || any || anyChecked || ruled
	for _, t := range slices.Concat(validated.Keys(), checked.Keys(), handRuled(used)) {
		if named, ok := types.Unalias(t).(*types.Named); ok {
			fact.Validated = append(fact.Validated, key(named))
		}
		fact.Inside = append(fact.Inside, inside(t, false)...)
	}
	// Few packages come here, and only they need a look at each name.
	if len(found) == 0 {
		return result
	}
	_, held := uses(pass.TypesInfo, "Authorize")
	vars := formvar.New(pass)
	for _, f := range found {
		// The call in the fix panics for a form with a problem, which an embedded pointer that
		// may be nil counts as.
		words := schema.TypeWords("%s", f.form)
		if words == "" || !form.Accepted(f.form) {
			continue
		}
		if f.method == "Authorize" {
			if !any && validated.At(f.form) == nil && !held && !asks(f.form, used) {
				result.unauthorized = append(result.unauthorized, f)
			}
			// A form that goes somewhere else may be validated there.
		} else if vars.Kept(f.stack) {
			result.unruled = append(result.unruled, Read{pass.Pkg.Path(), program.Place(pass, f.call.Pos()), f.name, words, inside(f.form, false), f.call})
		}
	}

	return result
}

// handRuled are the types whose Rules method the package names, and so may run by hand.
func handRuled(used map[*types.Func]bool) (forms []types.Type) {
	for method := range maps.Keys(used) {
		if recv := method.Signature().Recv(); recv != nil && method.Name() == "Rules" {
			t := recv.Type()
			if pointer, ok := types.Unalias(t).(*types.Pointer); ok {
				t = pointer.Elem()
			}
			forms = append(forms, t)
		}
	}

	return forms
}

// hasRules reports whether a form of type t has a Rules method. The framework runs it, or
// panics on its signature.
func hasRules(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)

	return ok && jobtype.Method(types.NewPointer(t), "Rules") != nil
}

// checkedForms are the types of the forms that validation.Validate is given. It reports also
// whether the package may validate any form: it gives that function a form of a type
// parameter, takes it as a value, or names a validation.Validator, which takes its form in
// an Input.
func checkedForms(info *types.Info, in *inspector.Inspector) (forms *typeutil.Map, any bool) {
	forms = &typeutil.Map{}
	calls := 0
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(info, call)
		if fn == nil || fn.Origin().FullName() != "go.laravel.com/validation.Validate" {
			return
		}
		calls++
		// One call may give all the arguments.
		if len(call.Args) < 2 {
			any = true
			return
		}
		target, ok := info.TypeOf(call.Args[1]).Underlying().(*types.Pointer)
		if !ok || schema.HasTypeParam(target.Elem()) {
			any = true
			return
		}
		forms.Set(target.Elem(), true)
	})
	named := 0
	for _, obj := range info.Uses {
		switch obj := obj.(type) {
		case *types.Func:
			if obj.Origin().FullName() == "go.laravel.com/validation.Validate" {
				named++
			}
		case *types.TypeName:
			any = any || obj.Pkg() != nil && obj.Pkg().Path() == "go.laravel.com/validation" && obj.Name() == "Validator"
		}
	}

	return forms, any || named > calls
}

// validating reports whether name is that of a method of web.Request that validates a form.
func validating(name string) bool {
	switch name {
	case "Validate", "ValidateInto", "ValidateIn", "ValidateIntoBag", "Query", "QueryInto":
		return true
	}

	return false
}

// validatesLater reports whether the package takes a method that validates a form
// as a value, which may then run for any form. One with a type argument, such as
// r.Validate[Post], runs for that form, which it adds to validated.
func validatesLater(info *types.Info, in *inspector.Inspector, validated *typeutil.Map) bool {
	found := false
	in.WithStack([]ast.Node{(*ast.SelectorExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		fn, ok := info.Uses[n.(*ast.SelectorExpr).Sel].(*types.Func)
		if !ok {
			return true
		}
		name := strings.TrimPrefix(fn.Origin().FullName(), request)
		if !validating(name) {
			return true
		}
		// A method that has no argument of the form's type names it.
		if instance, ok := info.Instances[n.(*ast.SelectorExpr).Sel]; ok {
			t := instance.TypeArgs.At(0)
			validated.Set(t, true)
			found = found || schema.HasTypeParam(t)

			return true
		}
		// What calls it where it is stands around it and its parentheses.
		at := len(stack) - 1
		for {
			if _, ok := stack[at-1].(*ast.ParenExpr); !ok {
				break
			}
			at--
		}
		call, called := stack[at-1].(*ast.CallExpr)
		found = found || !called || call.Fun != stack[at]

		return true
	})

	return found
}

// A finding is a call of the method of web.Request called name that only reads a form with
// the method called method.
type finding struct {
	call   *ast.CallExpr
	name   string
	form   types.Type
	method string
	stack  []ast.Node
}

// inMiddleware reports whether a function of stack is a middleware, after which the handler
// may validate the form.
func inMiddleware(info *types.Info, stack []ast.Node) bool {
	for _, n := range stack {
		var sig *ast.FuncType
		switch n := n.(type) {
		case *ast.FuncDecl:
			sig = n.Type
		case *ast.FuncLit:
			sig = n.Type
		default:
			continue
		}
		for _, param := range sig.Params.List {
			if typename.Is(info.TypeOf(param.Type), "go.laravel.com/web.Next") {
				return true
			}
		}
	}

	return false
}

// hasAuthorize reports whether a form of type t has an Authorize method. The framework runs
// it, or panics on its signature.
func hasAuthorize(t types.Type) bool {
	_, ok := t.Underlying().(*types.Struct)

	return ok && types.NewMethodSet(types.NewPointer(t)).Lookup(nil, "Authorize") != nil
}

// uses are the methods that the package names, called or not. It reports also whether a type
// that the package names holds an interface with a method of a form called name: a form may
// be in it.
func uses(info *types.Info, name string) (methods map[*types.Func]bool, held bool) {
	methods = map[*types.Func]bool{}
	for _, obj := range info.Uses {
		if fn, ok := obj.(*types.Func); ok {
			obj = fn.Origin()
			methods[fn.Origin()] = true
		}
		held = held || holdsAsker(obj.Type(), name, 4)
	}

	return methods, held
}

// holdsAsker reports whether t is an interface with the method of a form called name, or has
// one within depth steps: in a function's parameters and results, a field, or an element.
func holdsAsker(t types.Type, name string, depth int) bool {
	if t == nil || depth == 0 {
		return false
	}
	switch t := t.Underlying().(type) {
	case *types.Interface:
		for method := range t.Methods() {
			if method.Name() == name {
				return name == "Rules" || takesRequest(method)
			}
		}
	case *types.Signature:
		return holdsAsker(t.Params(), name, depth) || holdsAsker(t.Results(), name, depth)
	case *types.Tuple:
		for v := range t.Variables() {
			if holdsAsker(v.Type(), name, depth-1) {
				return true
			}
		}
	case *types.Struct:
		for v := range t.Fields() {
			if holdsAsker(v.Type(), name, depth-1) {
				return true
			}
		}
	case interface{ Elem() types.Type }:
		return holdsAsker(t.Elem(), name, depth-1)
	}

	return false
}

// asks reports whether used has a method of a form of type t that is given the request:
// Authorize, or one that may call it.
func asks(t types.Type, used map[*types.Func]bool) bool {
	for sel := range types.NewMethodSet(types.NewPointer(t)).Methods() {
		method := sel.Obj().(*types.Func).Origin()
		if used[method] && takesRequest(method) {
			return true
		}
	}

	return false
}

// takesRequest reports whether a parameter of fn is a *web.Request.
func takesRequest(fn *types.Func) bool {
	for v := range fn.Signature().Params().Variables() {
		if typename.Is(v.Type(), "*go.laravel.com/web.Request") {
			return true
		}
	}

	return false
}

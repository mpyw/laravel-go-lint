// Package unasked reports the calls of web.Request that read a form with an Authorize or a
// Rules method and never run it, such as r.Bind[UpdatePost](), so that everyone may send
// the form, or send anything in it.
//
// Bind and BindInto check the types alone, and call no method of the form
// (web/bind.go:96-110, with validate false at web/validate.go:809). JSON and JSONInto
// unmarshal the body and no more (web/body.go:95-125). Line numbers are those of
// go.laravel.com v0.5.0.
package unasked

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/formvar"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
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

// forms are the places of the form among the arguments of the methods that take one, or -1
// when it is the type argument. Those that asking doesn't have run its Authorize.
var forms = map[string]int{
	"Bind": -1, "BindInto": 0, "JSON": -1, "JSONInto": 0,
	"Validate": -1, "ValidateInto": 0, "ValidateIn": -1, "ValidateIntoBag": 1, "Query": -1, "QueryInto": 0,
}

// Run reports each such call for a form whose Authorize method, or else Rules method, the
// framework would run if the call validated the form. It is silent when the package may run
// the method another way.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	var found []finding
	var validated typeutil.Map
	// any is whether a call may validate any form.
	any := false
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		name, t := formOf(pass.TypesInfo, n.(*ast.CallExpr))
		switch {
		case name == "":
		case asking[name] == "" && (t == nil || schema.HasTypeParam(t)):
			any = true
		case asking[name] == "":
			validated.Set(t, true)
		case t == nil:
		case strings.HasSuffix(pass.Fset.File(n.Pos()).Name(), "_test.go") || inMiddleware(pass.TypesInfo, stack):
		case hasAuthorize(t):
			found = append(found, finding{n.(*ast.CallExpr), name, t, "Authorize", slices.Clone(stack)})
		case hasRules(t):
			found = append(found, finding{n.(*ast.CallExpr), name, t, "Rules", slices.Clone(stack)})
		}

		return true
	})
	// Few packages come here, and only they need a look at each name.
	if len(found) == 0 {
		return
	}
	used, held := uses(pass.TypesInfo, "Authorize")
	_, ruled := uses(pass.TypesInfo, "Rules")
	if any || validatesLater(pass.TypesInfo, in, &validated) {
		return
	}
	// checked are the types that validation.Validate is given, which runs their Rules.
	checked, anyChecked := checkedForms(pass.TypesInfo, in)
	vars := formvar.New(pass)
	for _, f := range found {
		if validated.At(f.form) != nil {
			continue
		}
		words := "Request." + f.name + " never runs the Authorize method of %s, since it only reads the input: call Request." + asking[f.name] + ", which runs the method before it reads the input"
		if f.method == "Authorize" {
			if held || asks(f.form, used) {
				continue
			}
		} else {
			// A form that goes somewhere else may be validated there.
			if ruled || anyChecked || checked.At(f.form) != nil || used[jobtype.Method(types.NewPointer(f.form), "Rules").Origin()] || !vars.Kept(f.stack) {
				continue
			}
			words = "Request." + f.name + " never runs the Rules method of %s, since it only reads the input: call Request." + asking[f.name] + ", which reads the input and runs the method"
		}
		// The call in the fix panics for a form with a problem, which an embedded pointer that
		// may be nil counts as.
		if form.Requested(f.form, false, true) != nil {
			continue
		}
		if words := schema.TypeWords(words, f.form); words != "" {
			pass.ReportRangef(f.call, "%s", words)
		}
	}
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
		place, takes := forms[name]
		if !takes || asking[name] != "" {
			return true
		}
		if place < 0 {
			t := info.Instances[n.(*ast.SelectorExpr).Sel].TypeArgs.At(0)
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

// formOf is the name of the method of web.Request that call runs, when it takes a form, and
// the type of the form, or nil when that isn't known.
func formOf(info *types.Info, call *ast.CallExpr) (string, types.Type) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return "", nil
	}
	name := strings.TrimPrefix(fn.Origin().FullName(), request)
	at, ok := forms[name]
	if !ok {
		return "", nil
	}
	if at < 0 {
		// No argument has the type, so the call names it.
		return name, info.TypeOf(ast.Unparen(call.Fun).(*ast.IndexExpr).Index)
	}
	args := entry.Args(info, call)
	// One call may give all the arguments.
	if len(args) <= at {
		return name, nil
	}
	pointer, ok := info.TypeOf(args[at]).Underlying().(*types.Pointer)
	if !ok {
		return name, nil
	}

	return name, pointer.Elem()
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
			if info.TypeOf(param.Type).String() == "go.laravel.com/web.Next" {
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
		asker := types.NewMethodSet(t).Lookup(nil, name)

		return asker != nil && (name == "Rules" || takesRequest(asker.Obj().(*types.Func)))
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
		if v.Type().String() == "*go.laravel.com/web.Request" {
			return true
		}
	}

	return false
}

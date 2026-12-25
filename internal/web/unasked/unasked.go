// Package unasked reports the calls of web.Request that read a form with an Authorize
// method and never run it, such as r.Bind[UpdatePost](), so that everyone may send the form.
package unasked

import (
	"go/ast"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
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

// Run reports each such call for a form whose Authorize method the framework would run if
// the call validated the form. It is silent when the code may run the method another way.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	run, any := authorizing(pass)
	if any {
		return
	}
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push || strings.HasSuffix(pass.Fset.File(n.Pos()).Name(), "_test.go") {
			return push
		}
		name, t := formOf(pass.TypesInfo, n.(*ast.CallExpr))
		instead := asking[name]
		if instead == "" || t == nil {
			return true
		}
		method := authorize(t)
		if method == nil || run[method] || asked(pass.TypesInfo, stack, t) {
			return true
		}
		// The call in the fix panics for a form with a problem, which an embedded pointer that
		// may be nil counts as.
		if form.Requested(t, false, true) != nil {
			return true
		}
		if words := schema.TypeWords("Request."+name+" never runs the Authorize method of %s, since it only reads the input: call Request."+instead+", which runs the method first, and then the form's rules", t); words != "" {
			pass.ReportRangef(n, "%s", words)
		}

		return true
	})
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

// authorize is the Authorize method that the framework runs for a form of type t, or nil.
func authorize(t types.Type) *types.Func {
	if _, ok := t.Underlying().(*types.Struct); !ok {
		return nil
	}
	sel := types.NewMethodSet(types.NewPointer(t)).Lookup(nil, "Authorize")
	if sel == nil {
		return nil
	}
	method := sel.Obj().(*types.Func).Origin()
	if !takesRequest(method) {
		return nil
	}

	return method
}

// takesRequest reports whether fn has the signature func(*web.Request) error.
func takesRequest(fn *types.Func) bool {
	sig := fn.Signature()

	return sig.Params().Len() == 1 && sig.Params().At(0).Type().String() == "*go.laravel.com/web.Request" &&
		sig.Results().Len() == 1 && sig.Results().At(0).Type().String() == "error"
}

// authorizing are the Authorize methods that the package names, called or not. It reports
// also whether one is an interface's, since any form may be in it.
func authorizing(pass *analysis.Pass) (run map[*types.Func]bool, any bool) {
	run = map[*types.Func]bool{}
	for _, obj := range pass.TypesInfo.Uses {
		fn, ok := obj.(*types.Func)
		if !ok || fn.Name() != "Authorize" || !takesRequest(fn) {
			continue
		}
		run[fn.Origin()] = true
		if recv := fn.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
			any = true
		}
	}

	return run, any
}

// asked reports whether the outermost function of stack may authorize a form of type t in
// another way: it validates one, it gives one to a function that takes what has an Authorize
// method, or it holds a middleware, after which the handler may validate the form.
func asked(info *types.Info, stack []ast.Node, t types.Type) bool {
	found := false
	for _, n := range stack {
		switch n.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
		default:
			continue
		}
		ast.Inspect(n, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncType:
				for _, param := range n.Params.List {
					found = found || info.TypeOf(param.Type).String() == "go.laravel.com/web.Next"
				}
			case *ast.CallExpr:
				name, given := formOf(info, n)
				found = found || given != nil && asking[name] == "" && types.Identical(given, t) || handsOn(info, n, t)
			}

			return !found
		})

		break
	}

	return found
}

// handsOn reports whether call gives a t, or a pointer to one, to a parameter whose
// interface or constraint has an Authorize method.
func handsOn(info *types.Info, call *ast.CallExpr, t types.Type) bool {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return false
	}
	params := fn.Origin().Signature().Params()
	args := entry.Args(info, call)
	for i := range min(params.Len(), len(args)) {
		given := info.TypeOf(args[i])
		if pointer, ok := given.Underlying().(*types.Pointer); ok {
			given = pointer.Elem()
		}
		held, ok := params.At(i).Type().Underlying().(*types.Interface)
		if ok && types.Identical(given, t) && types.NewMethodSet(held).Lookup(nil, "Authorize") != nil {
			return true
		}
	}

	return false
}

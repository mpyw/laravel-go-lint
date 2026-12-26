// Package application reads the options that a program starts an application with: the
// function of its middleware, its user providers, and what its routes run.
package application

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/route/handler"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
)

const (
	framework = "go.laravel.com"
	authPath  = framework + "/auth"
)

// An Application is what the options of a program set up.
type Application struct {
	// Middleware is the name of the function of its middleware, or "".
	Middleware string
	Providers  map[string]Provider
	// Web are the functions that its web routes run, Others those of its other routes, and
	// All both.
	Web, Others, All map[string]bool
}

// A Provider is one laravel.Users of the options.
type Provider struct {
	// Reset and Remember are set when auth.ModelUsers has the FindByEmail and the
	// UpdateRememberToken that run for the provider.
	Reset, Remember bool
	// Unverified is what auth.VerifyEmail returns, when the provider can't store a
	// verification.
	Unverified string
	At         ast.Expr
}

// Of reads the application of a program, or gives nil when its options aren't all
// written in the main package: in the one call of laravel.Run or laravel.New, or in a function
// that only returns them.
func Of(pass *analysis.Pass) *Application {
	if program.Main(pass.Pkg) == nil {
		return nil
	}
	var calls []*ast.CallExpr
	uses := 0
	for n := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).PreorderSeq((*ast.CallExpr)(nil), (*ast.Ident)(nil)) {
		if pathvalue.InTest(pass, n) {
			continue
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			if starts(typeutil.Callee(pass.TypesInfo, n)) {
				calls = append(calls, n)
			}
		case *ast.Ident:
			if starts(pass.TypesInfo.Uses[n]) {
				uses++
			}
		}
	}
	if len(calls) != 1 || uses != 1 {
		return nil
	}
	options := written(pass, calls[0].Args[0])
	if options == nil {
		return nil
	}
	fields := fieldsOf(options)
	providers, ok := providersOf(pass, fields["Users"])
	if !ok {
		return nil
	}
	app := &Application{Providers: providers}
	if e := fields["Middleware"]; e != nil {
		app.Middleware = handler.Name(pass, e)
	}
	app.route(pass, fields["Routes"])

	return app
}

// starts reports whether object is a function that starts an application with options.
func starts(object types.Object) bool {
	fn, ok := object.(*types.Func)

	return ok && (fn.FullName() == framework+".Run" || fn.FullName() == framework+".New")
}

// written gives the literal of e, or the one that a function of the package only returns.
func written(pass *analysis.Pass, e ast.Expr) *ast.CompositeLit {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		lit, _ := ast.Unparen(e).(*ast.CompositeLit)

		return lit
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	for n := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).PreorderSeq((*ast.FuncDecl)(nil)) {
		decl := n.(*ast.FuncDecl)
		if fn == nil || pass.TypesInfo.Defs[decl.Name] != fn || len(decl.Body.List) != 1 {
			continue
		}
		if result, ok := decl.Body.List[0].(*ast.ReturnStmt); ok && len(result.Results) == 1 {
			lit, _ := ast.Unparen(result.Results[0]).(*ast.CompositeLit)

			return lit
		}
	}

	return nil
}

func fieldsOf(lit *ast.CompositeLit) map[string]ast.Expr {
	fields := map[string]ast.Expr{}
	for _, elt := range lit.Elts {
		if pair, ok := elt.(*ast.KeyValueExpr); ok {
			fields[pair.Key.(*ast.Ident).Name] = pair.Value
		}
	}

	return fields
}

// providersOf reads the list of the providers, by their user types. It reports false when the
// list, or one of its elements, isn't written out.
func providersOf(pass *analysis.Pass, list ast.Expr) (map[string]Provider, bool) {
	all := map[string]Provider{}
	if list == nil || pass.TypesInfo.Types[list].IsNil() {
		return all, true
	}
	lit, ok := ast.Unparen(list).(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	for _, elt := range lit.Elts {
		call, ok := Element(elt).(*ast.CallExpr)
		if !ok {
			return nil, false
		}
		user := UserOf(pass.TypesInfo, call)
		if user == nil {
			return nil, false
		}
		p := Provider{At: call.Args[0]}
		// What a value of an interface holds isn't known, and nil holds none.
		if t := pass.TypesInfo.TypeOf(call.Args[0]); !types.IsInterface(t) && t != types.Typ[types.UntypedNil] {
			p.Reset, p.Remember, p.Unverified = ofModelUsers(t, "FindByEmail"), ofModelUsers(t, "UpdateRememberToken"), unverified(t, user)
		}
		all[Key(user)] = p
	}

	return all, true
}

// UserOf returns the user type of a call of laravel.Users, or nil for any other call.
func UserOf(info *types.Info, call *ast.CallExpr) types.Type {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil || fn.Origin().FullName() != framework+".Users" {
		return nil
	}
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok {
		fun = sel.Sel
	}

	return info.Instances[fun.(*ast.Ident)].TypeArgs.At(0)
}

// route reads what the Routes of the options run.
func (app *Application) route(pass *analysis.Pass, routes ast.Expr) {
	lit, ok := ast.Unparen(routes).(*ast.CompositeLit)
	if !ok {
		return
	}
	fields := fieldsOf(lit)
	routed := func(kinds ...string) map[string]bool {
		var roots []string
		for _, kind := range kinds {
			if e := fields[kind]; e != nil {
				if name := handler.Name(pass, e); name != "" {
					roots = append(roots, name)
				}
			}
		}

		return pass.ResultOf[handler.Analyzer].(handler.Result).Fact.Routed(roots...)
	}
	app.Web, app.Others, app.All = routed("Web"), routed("API", "Bare"), routed("Web", "API", "Bare")
}

// Lists gives the lists of providers that a package writes as the Users of the options.
func Lists(pass *analysis.Pass, in *inspector.Inspector) (lists []*ast.CompositeLit) {
	add := func(key, value ast.Expr) {
		id, ok := key.(*ast.Ident)
		if !ok || program.Option(pass.TypesInfo, id) != "Users" {
			return
		}
		lit, ok := ast.Unparen(value).(*ast.CompositeLit)
		if !ok {
			return
		}
		if list, ok := pass.TypesInfo.TypeOf(lit).Underlying().(*types.Slice); ok && removed.Named(list.Elem(), framework) == "UserProvider" {
			lists = append(lists, lit)
		}
	}
	for n := range in.PreorderSeq((*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil)) {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			add(n.Key, n.Value)
		case *ast.AssignStmt:
			for i, lhs := range n.Lhs {
				if sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr); ok && len(n.Lhs) == len(n.Rhs) {
					add(sel.Sel, n.Rhs[i])
				}
			}
		}
	}

	return lists
}

// Element gives the value of an element of a list, without its index.
func Element(elt ast.Expr) ast.Expr {
	if kv, ok := elt.(*ast.KeyValueExpr); ok {
		elt = kv.Value
	}

	return ast.Unparen(elt)
}

// ofModelUsers reports whether the method called name of t is auth.ModelUsers'.
func ofModelUsers(t types.Type, name string) bool {
	method := jobtype.Method(t, name)

	return method != nil && removed.Named(method.Origin().Signature().Recv().Type(), authPath) == "ModelUsers"
}

// unverified is the error that auth.VerifyEmail returns for the provider t of user, or ""
// when t is an auth.EmailVerifier of it (auth/verification.go:123).
func unverified(t, user types.Type) string {
	if method := jobtype.Method(t, "MarkEmailAsVerified"); method != nil {
		signature := method.Signature()
		if signature.Params().Len() == 2 && signature.Results().Len() == 1 && !signature.Variadic() &&
			removed.Named(signature.Params().At(0).Type(), "context") == "Context" &&
			types.Identical(signature.Params().At(1).Type(), types.NewPointer(user)) &&
			types.Identical(signature.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
			return ""
		}
	}

	return schema.TypeWords("VerifyEmail stores the verification with the application's Users, but %s has no MarkEmailAsVerified method: add one, or embed auth.ModelUsers", t)
}

// Key names a user type, whatever alias of it, or of its type arguments, is written.
func Key(user types.Type) string {
	switch user := types.Unalias(user).(type) {
	case *types.Pointer:
		return "*" + Key(user.Elem())
	case *types.Named:
		name := types.TypeString(user.Origin().Obj().Type(), nil)
		for arg := range user.TypeArgs().Types() {
			name += "," + Key(arg)
		}

		return name
	default:
		return types.TypeString(user, nil)
	}
}

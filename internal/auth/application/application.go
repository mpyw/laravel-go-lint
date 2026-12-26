// Package application finds, across packages, the options that a program starts an application
// with: the function of its middleware, its user providers, and what its routes run.
//
// In an application that laravel new makes, main.go has laravel.Run(bootstrap.Options()), and
// bootstrap/app.go the function that returns the options (docs/structure.md of the framework).
// So what such a function returns is a fact, and package main reads it.
package application

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/app/removed"
	"github.com/mpyw/laravel-go-lint/internal/auth/stacks"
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

// A Fact holds the functions of a package that only return options. A package that calls one
// imports it, so the fact has none of other packages.
type Fact struct{ Functions []Function }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Function is one whose body only returns a literal of laravel.Options.
type Function struct {
	Name string
	Options
}

// Options are what a literal of laravel.Options sets up.
type Options struct {
	// Middleware is the name of the function of its middleware, or "".
	Middleware string
	// Web are the names of the functions that it gives its router of web routes, and Others
	// those of its other routes.
	Web, Others []string
	// Listed is set when Providers has each provider of the options.
	Listed    bool
	Providers []Provider
	// Served is set when one of the options is of no use but to a request. An application that
	// answers one serves all its routes. A worker may have routes only for the URLs in its
	// mails, and has none of these options.
	Served bool
}

// A Provider is one laravel.Users of the options.
type Provider struct {
	// User is the Key of its user type.
	User string
	// Reset and Remember are set when auth.ModelUsers has the FindByEmail and the
	// UpdateRememberToken that run for the provider.
	Reset, Remember bool
	// Unverified is what auth.VerifyEmail returns, when the provider can't store a
	// verification.
	Unverified string
	Place      string
	// at is known only in the package of the provider.
	at token.Pos
}

// Pos is where the provider is, in its own package.
func (p Provider) Pos() token.Pos { return p.at }

// An Application is what a program starts, and serves. A nil one isn't known, or may answer no
// request.
type Application struct {
	Options
	// WebRuns are the functions that its web routes run, OthersRun those of its other routes,
	// and Runs both.
	WebRuns, OthersRun, Runs map[string]bool
}

// Analyzer records the Fact of each package, and gives the *Application of a main package. It
// is nil when the package doesn't start one that is Served, with options that are written out: in
// the one call of laravel.Run or laravel.New, or in a function that only returns them, of the
// package or of one that it imports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelapplications",
	Doc:        "find the options that a program starts an application with",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, handler.Analyzer},
	FactTypes:  []analysis.Fact{(*Fact)(nil)},
	ResultType: reflect.TypeFor[*Application](),
	Run:        func(pass *analysis.Pass) (any, error) { return find(pass), nil },
}

func find(pass *analysis.Pass) *Application {
	if program.Framework(pass.Pkg) {
		return nil
	}
	fact := &Fact{}
	// uses are the names of laravel.Run and laravel.New, and calls their calls.
	uses, calls := 0, []*ast.CallExpr(nil)
	for n := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).PreorderSeq((*ast.FuncDecl)(nil), (*ast.CallExpr)(nil), (*ast.Ident)(nil)) {
		if pathvalue.InTest(pass, n) {
			continue
		}
		switch n := n.(type) {
		case *ast.FuncDecl:
			if lit := returned(pass, n); lit != nil {
				fact.Functions = append(fact.Functions, Function{pass.TypesInfo.Defs[n.Name].(*types.Func).FullName(), read(pass, lit)})
			}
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
	if len(fact.Functions) > 0 {
		pass.ExportPackageFact(fact)
	}
	if program.Main(pass.Pkg) == nil || len(calls) != 1 || uses != 1 {
		return nil
	}
	options, ok := given(pass, calls[0].Args[0], fact)
	if !ok || !options.Served {
		return nil
	}
	routes := pass.ResultOf[handler.Analyzer].(handler.Result).Fact

	return &Application{options, routes.Routed(options.Web...), routes.Routed(options.Others...), routes.Routed(options.Roots()...)}
}

// Roots are the names of all functions that the options give a router.
func (o Options) Roots() []string { return slices.Concat(o.Web, o.Others) }

// starts reports whether object is a function that starts an application with options.
func starts(object types.Object) bool {
	fn, ok := object.(*types.Func)

	return ok && (fn.FullName() == framework+".Run" || fn.FullName() == framework+".New")
}

// returned gives the literal of laravel.Options that fn only returns, or nil. A function
// without a body is written in another language, or linked by its name.
func returned(pass *analysis.Pass, fn *ast.FuncDecl) *ast.CompositeLit {
	if fn.Body == nil || len(fn.Body.List) != 1 {
		return nil
	}
	result, ok := fn.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(result.Results) != 1 {
		return nil
	}

	return literal(pass, result.Results[0])
}

// literal gives e when it is a literal of laravel.Options, or nil.
func literal(pass *analysis.Pass, e ast.Expr) *ast.CompositeLit {
	lit, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || removed.Named(pass.TypesInfo.TypeOf(lit), framework) != "Options" {
		return nil
	}

	return lit
}

// given reads the options e, which are a literal, or what a function of own or of the fact of
// an imported package returns. The method of an embedded type may be of a package that isn't
// imported, whose fact go vet doesn't give.
func given(pass *analysis.Pass, e ast.Expr, own *Fact) (Options, bool) {
	if lit := literal(pass, e); lit != nil {
		return read(pass, lit), true
	}
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return Options{}, false
	}
	fn := typeutil.StaticCallee(pass.TypesInfo, call)
	if fn == nil {
		return Options{}, false
	}
	fact := own
	if fn.Pkg() != pass.Pkg {
		fact = &Fact{}
		if slices.Contains(pass.Pkg.Imports(), fn.Pkg()) {
			pass.ImportPackageFact(fn.Pkg(), fact)
		}
	}
	i := slices.IndexFunc(fact.Functions, func(f Function) bool { return f.Name == fn.FullName() })
	if i < 0 {
		return Options{}, false
	}

	return fact.Functions[i].Options, true
}

func read(pass *analysis.Pass, lit *ast.CompositeLit) (o Options) {
	fields := fieldsOf(lit)
	o.Providers, o.Listed = providersOf(pass, fields["Users"])
	for _, name := range []string{"Middleware", "Users", "SocialProviders"} {
		o.Served = o.Served || fields[name] != nil && !pass.TypesInfo.Types[fields[name]].IsNil()
	}
	if e := fields["Middleware"]; e != nil {
		o.Middleware = handler.Name(pass, e)
	}
	routes, ok := ast.Unparen(fields["Routes"]).(*ast.CompositeLit)
	if !ok {
		return o
	}
	named := func(kinds ...string) (names []string) {
		for _, kind := range kinds {
			if e := fieldsOf(routes)[kind]; e != nil {
				if name := handler.Name(pass, e); name != "" {
					names = append(names, name)
				}
			}
		}

		return names
	}
	o.Web, o.Others = named("Web"), named("API", "Bare")

	return o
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

// providersOf reads the list of the providers. It reports false when the list, or one of its
// elements, isn't written out, or is for a type that a caller chooses.
func providersOf(pass *analysis.Pass, list ast.Expr) (all []Provider, ok bool) {
	if list == nil || pass.TypesInfo.Types[list].IsNil() {
		return nil, true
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
		if user == nil || stacks.Generic(user) {
			return nil, false
		}
		at := call.Args[0].Pos()
		p := Provider{User: Key(user), Place: program.Place(pass, at), at: at}
		// What a value of an interface holds isn't known, and nil holds none.
		if t := pass.TypesInfo.TypeOf(call.Args[0]); !types.IsInterface(t) && t != types.Typ[types.UntypedNil] {
			p.Reset, p.Remember, p.Unverified = ofModelUsers(t, "FindByEmail"), ofModelUsers(t, "UpdateRememberToken"), unverified(t, user)
		}
		all = append(all, p)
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

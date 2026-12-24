// Package services reports the services that laravel.BuildServices keeps as a
// **T, since its function returns a *T, while laravel.ServicesOf asks for the *T.
// Line numbers are those of go.laravel.com v0.5.0.
//
// ServicesOf takes the first of the application's services that is of the type it
// asks for (laravel.go:822-829), so a *T and a **T are two types.
// laravel.BuildServices keeps a pointer to what its function returns (:803-809).
//
// The code that asks is mostly a From function beside the type, which the
// package that builds the services imports. So what a package asks for is a fact,
// which the packages that import it read.
//
// Another registration may give the *T, in an application of its own. The rest of
// an application's services come from Registrar.Services and laravel.Builder, and
// from any other function in laravel.Options.Services. These have no report. They
// only show that there may be a *T, and so does each that can't be read.
package services

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
)

const (
	laravel   = "go.laravel.com"
	registrar = "(*go.laravel.com.Registrar).Services"
)

// own are the services that every application has (laravel.go:685).
var own = []string{"*go.laravel.com/workflow.Workflows", "*go.laravel.com/search.Searcher"}

// A Fact is the types of the services that a package asks for with
// laravel.ServicesOf, and those of the ones that it registers.
type Fact struct {
	Asked, Registered []string
	// Unknown is whether it may register one of a type that isn't in Registered.
	Unknown bool
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string {
	return fmt.Sprintf("asks for %q, registers %q", f.Asked, f.Registered)
}

// add adds what another package's fact says.
func (f *Fact) add(other Fact) {
	f.Asked = append(f.Asked, other.Asked...)
	f.Registered = append(f.Registered, other.Registered...)
	f.Unknown = f.Unknown || other.Unknown
}

// register adds services of type t.
func (f *Fact) register(t types.Type) {
	name, ok := nameOf(t)
	if !ok {
		f.Unknown = true
		return
	}
	f.Registered = append(f.Registered, name)
}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each package, and gives its Reports. It is one of
// its own, as package named's is, since analysistest takes a fact of the analyzer
// that it tests for a mistake, unless a want names it.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelservices",
	Doc:        "find the types that packages register an application's services as, and those that they ask for",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each laravel.BuildServices of a package that keeps a **T, where the
// package, or one that it imports, asks for the *T.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

// A built is a laravel.BuildServices whose function returns a pointer.
type built struct {
	at      *ast.Ident
	build   string // the function, as words has it
	pointer *types.Pointer
}

// check compares what a package builds with what it and its imports ask for, and
// exports the Fact. There is no report when one of them may register the *T, or
// asks for the **T. The code that asks for the *T may then run in another
// application.
func check(pass *analysis.Pass) (reports Reports) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == laravel }) {
		return nil
	}
	fact, builds := read(pass)
	exported := fact
	pass.ExportPackageFact(&exported)
	fact.add(Fact{Registered: own})
	for _, p := range pass.Pkg.Imports() {
		var imported Fact
		if pass.ImportPackageFact(p, &imported) {
			fact.add(imported)
		}
	}
	if fact.Unknown {
		return nil
	}
	for _, b := range builds {
		name, _ := nameOf(b.pointer)
		if slices.Contains(fact.Asked, name) && !slices.Contains(fact.Asked, "*"+name) && !slices.Contains(fact.Registered, name) {
			reports = append(reports, analysis.Diagnostic{Pos: b.at.Pos(), End: b.at.End(), Message: words(b.build, b.pointer)})
		}
	}

	return reports
}

// words says why ServicesOf doesn't find what BuildServices keeps, and gives the
// fix. The types have names, so their text is known.
func words(build string, pointer *types.Pointer) string {
	return schema.TypeWords("laravel.ServicesOf[%s] panics, since %s returns a pointer and laravel.BuildServices adds another, which makes a %s: declare %s to return %s, not %s",
		pointer, build, types.NewPointer(pointer), build, pointer.Elem(), pointer)
}

// builderOf is what words calls the function that a laravel.BuildServices is
// given: its name as the call has it, when it has one, without the types that it
// is instantiated with.
func builderOf(info *types.Info, given ast.Expr) string {
	given = ast.Unparen(given)
	switch index := given.(type) {
	case *ast.IndexExpr:
		// The index of a slice of functions is a value.
		if info.Types[index.Index].IsType() {
			given = index.X
		}
	case *ast.IndexListExpr:
		given = index.X
	}
	switch given := given.(type) {
	case *ast.Ident:
		return given.Name
	case *ast.SelectorExpr:
		if base, ok := given.X.(*ast.Ident); ok {
			return base.Name + "." + given.Sel.Name
		}
	}

	return "the function"
}

// read finds what a package asks for and registers.
func read(pass *analysis.Pass) (fact Fact, builds []built) {
	// known are the names of Registrar.Services and of laravel.Options.Services
	// where what they are given is read. Any other use of them may register
	// anything.
	known := map[*ast.Ident]bool{}
	// given is what each laravel.BuildServices is given, by its name in the call.
	// The call comes first.
	given := map[*ast.Ident]ast.Expr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil), (*ast.CallExpr)(nil), (*ast.Ident)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok && buildsServices(pass.TypesInfo, n.Value) {
				known[id] = true
			}
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				field, ok := ast.Unparen(target).(*ast.SelectorExpr)
				if ok && len(n.Lhs) == len(n.Rhs) && buildsServices(pass.TypesInfo, n.Rhs[i]) {
					known[field.Sel] = true
				}
			}
		case *ast.CallExpr:
			if buildsServices(pass.TypesInfo, n) {
				ast.Inspect(n.Fun, func(part ast.Node) bool {
					if id, ok := part.(*ast.Ident); ok {
						given[id] = n.Args[0]
					}

					return true
				})
			}
			fn := typeutil.StaticCallee(pass.TypesInfo, n)
			if fn == nil || fn.FullName() != registrar {
				return
			}
			known[ast.Unparen(n.Fun).(*ast.SelectorExpr).Sel] = true
			// A method expression is given the registrar first.
			fact.register(pass.TypesInfo.TypeOf(n.Args[len(n.Args)-1]))
		case *ast.Ident:
			if known[n] {
				return
			}
			switch obj := pass.TypesInfo.Uses[n].(type) {
			case *types.Var:
				if obj.Name() == "Services" && obj.Pkg().Path() == laravel {
					fact.Unknown = true
				}
			case *types.Func:
				switch name := obj.FullName(); {
				case name == laravel+".ServicesOf":
					if asked, ok := nameOf(argumentOf(pass.TypesInfo, n)); ok {
						fact.Asked = append(fact.Asked, asked)
					}
				case name == laravel+".Builder":
					fact.register(types.NewPointer(argumentOf(pass.TypesInfo, n)))
				case name == laravel+".BuildServices":
					returned := argumentOf(pass.TypesInfo, n)
					fact.register(types.NewPointer(returned))
					if pointer, ok := types.Unalias(returned).(*types.Pointer); ok {
						builds = append(builds, built{n, builderOf(pass.TypesInfo, given[n]), pointer})
					}
				case name == registrar || mayBeRegistrars(obj):
					fact.Unknown = true
				}
			}
		}
	})

	return fact, builds
}

// buildsServices reports whether e is a call of laravel.BuildServices.
func buildsServices(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && fn.FullName() == laravel+".BuildServices"
}

// argumentOf is the type argument of the generic function that id names.
func argumentOf(info *types.Info, id *ast.Ident) types.Type {
	return info.Instances[id].TypeArgs.At(0)
}

// mayBeRegistrars reports whether fn is a method of an interface that a
// *laravel.Registrar implements with its Services.
func mayBeRegistrars(fn *types.Func) bool {
	signature := fn.Signature()

	return fn.Name() == "Services" && signature.Recv() != nil && types.IsInterface(signature.Recv().Type()) && signature.Params().Len() == 1
}

// nameOf is the name of a type with its package's path, one name for each type,
// whatever alias gives it. It is only of a type that its package declares, one
// instantiated with such types, and a pointer to one of these. Of any other, such
// as an interface, a type parameter, or a type declared in a function, it returns
// false.
func nameOf(t types.Type) (string, bool) {
	switch t := types.Unalias(t).(type) {
	case *types.Pointer:
		name, ok := nameOf(t.Elem())

		return "*" + name, ok
	case *types.Basic:
		// byte is uint8.
		return types.Typ[t.Kind()].Name(), true
	case *types.Named:
		obj := t.Obj()
		if types.IsInterface(t) || obj.Parent() != obj.Pkg().Scope() {
			return "", false
		}
		name := obj.Pkg().Path() + "." + obj.Name()
		for argument := range t.TypeArgs().Types() {
			text, ok := nameOf(argument)
			if !ok {
				return "", false
			}
			name += "[" + text + "]"
		}

		return name, true
	}

	return "", false
}

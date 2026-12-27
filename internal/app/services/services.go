// Package services reports the services of an application that laravel.ServicesOf asks
// for as another type than laravel.BuildServices keeps, so that it panics.
// Line numbers are those of go.laravel.com v0.7.0.
//
// laravel.BuildServices keeps a pointer or an interface as its function returns it, and
// a pointer to any other value (laravel.go:819-831). ServicesOf takes the first of the
// application's services that a type assertion to its type argument accepts (:845-850).
// It panics for a *T when it is asked for a T or a **T, and names both types
// (:851-860). For an interface, it is asked for a pointer to it, which was right before
// v0.7.0, and says that there are no such services (:861).
//
// The code that asks is mostly a From function beside the type, which the
// package that builds the services imports. So what a package asks for is a fact,
// which the packages that import it read.
//
// Another registration may give what is asked for, in an application of its own. The rest
// of an application's services come from Registrar.Services and laravel.Builder, and
// from any other function in laravel.Options.Services. For the report on
// laravel.BuildServices, they only show that there may be such services, and so does each
// that can't be read. Such a function has a report of its own in a program (plain.go).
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

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
)

const (
	laravel   = "go.laravel.com"
	registrar = "(*go.laravel.com.Registrar).Services"
)

// own are the services that every application has (laravel.go:700).
var own = []string{"*go.laravel.com/workflow.Workflows", "*go.laravel.com/search.Searcher"}

// A Fact is the types of the services that a package asks for with
// laravel.ServicesOf, and those of the ones that it registers.
type Fact struct {
	Asked, Registered []string
	// Unknown is whether it may register one of a type that isn't in Registered, and
	// Methodical whether it may register one that has methods, since an interface asks
	// for them.
	Unknown, Methodical bool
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
	f.Methodical = f.Methodical || other.Methodical
}

// register adds services of type t. An interface holds services of another type.
func (f *Fact) register(t types.Type) {
	name, ok := nameOf(t)
	switch {
	case !ok:
		f.Unknown = true
	case !types.IsInterface(t):
		f.Registered = append(f.Registered, name)
	case t.Underlying().(*types.Interface).NumMethods() == 0:
		f.Unknown = true
	default:
		f.Methodical = true
	}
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

// Run reports each laravel.BuildServices of a package that keeps services as another type
// than the package, or one that it imports, asks for. In a program it reports the function
// that does so without laravel.BuildServices.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
	for _, d := range pass.ResultOf[PlainAnalyzer].(program.Reports) {
		pass.Report(d)
	}
}

// A built is a laravel.BuildServices, with the type that it keeps services as.
type built struct {
	at   *ast.Ident
	kept types.Type
}

// check compares what a package builds with what it and its imports ask for, and
// exports the Fact. There is no report when one of them may register what is asked for,
// or asks for what is kept. The code that asks for another type may then run in another
// application.
func check(pass *analysis.Pass) (reports Reports) {
	if !slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == laravel }) {
		return nil
	}
	this := read(pass, nil)
	fact := this.fact
	// The function may register services of any type here.
	fact.Unknown = fact.Unknown || len(this.plain) > 0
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
	for _, b := range this.builds {
		for _, asked := range near(b.kept) {
			want, _ := nameOf(asked)
			have, _ := nameOf(b.kept)
			if fact.lacks(want, have, methodical(asked)) {
				reports = append(reports, analysis.Diagnostic{Pos: b.at.Pos(), End: b.at.End(), Message: words(b.kept, asked, true)})
			}
		}
	}

	return reports
}

// near returns the types that code may ask for in place of kept. A pointer to an
// interface has none but its own pointer, since other services may implement it. A
// pointer type with a name is another type than the pointer that it is declared as.
func near(kept types.Type) []types.Type {
	asked := []types.Type{types.NewPointer(kept)}
	if unnamed := pointerOf(kept); unnamed != nil {
		asked = append(asked, unnamed)
	}
	if pointer, ok := types.Unalias(kept).(*types.Pointer); ok && !types.IsInterface(pointer.Elem()) {
		asked = append(asked, pointer.Elem())
	}

	return asked
}

// pointerOf is the pointer that t is declared as, or nil when t is no pointer type with a
// name.
func pointerOf(t types.Type) types.Type {
	if _, ok := types.Unalias(t).(*types.Named); !ok {
		return nil
	}
	if pointer, ok := t.Underlying().(*types.Pointer); ok {
		return pointer
	}

	return nil
}

// methodical reports whether t has methods, so that it may be what an interface holds.
func methodical(t types.Type) bool { return types.NewMethodSet(t).Len() > 0 }

// lacks reports whether an application is asked for services of the type want, and is
// certain to hold none, but those of the type have. ServicesOf names the first of the
// services whose type is near the one asked for, so there is no other of these. The last
// argument is whether want has methods.
func (f *Fact) lacks(want, have string, methods bool) bool {
	if !slices.Contains(f.Asked, want) || slices.Contains(f.Asked, have) || slices.Contains(f.Registered, want) {
		return false
	}
	if f.Methodical && methods {
		return false
	}

	return !slices.ContainsFunc(f.Registered, func(name string) bool {
		return name != have && (name == "*"+want || "*"+name == want)
	})
}

// words says what ServicesOf panics with when it is asked for the type asked, and the
// application holds services of the type kept, which laravel.BuildServices built or not.
func words(kept, asked types.Type, built bool) string {
	const none = "the application has no services of type %s: build them in laravel.Options.Services, or install the package that registers them in laravel.Options.Packages"
	unnamed := pointerOf(kept)
	switch {
	case types.IsInterface(kept):
		return hint.Add(schema.TypeWords(none, asked), schema.TypeWords("pass %s to laravel.ServicesOf, not a pointer to it", kept))
	case unnamed != nil && types.Identical(asked, unnamed):
		return hint.Add(schema.TypeWords(none, asked), schema.TypeWords("pass %s to laravel.ServicesOf, the type that the application keeps", kept))
	}
	registered := ""
	if built && !isPointerOrInterface(asked) {
		registered = "change laravel.ServicesOf: laravel.BuildServices always keeps a pointer"
	}

	return hint.Add(schema.TypeWords("the application has services of type %[1]s, not %[2]s: pass %[1]s to laravel.ServicesOf, or register %[2]s instead", kept, asked), registered)
}

// keptAs returns the type that laravel.BuildServices keeps what its function returns as.
func keptAs(returned types.Type) types.Type {
	if isPointerOrInterface(returned) {
		return returned
	}

	return types.NewPointer(returned)
}

func isPointerOrInterface(t types.Type) bool {
	switch t.Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return true
	}

	return false
}

// An ask is a laravel.ServicesOf of the type of a name, in a declaration of the package.
type ask struct {
	name string
	in   ast.Decl
}

// A reading is what a package does with services.
type reading struct {
	fact Fact
	asks []ask
	// open is whether it asks for a type that its caller chooses.
	open bool
	// built counts the laravel.BuildServices that laravel.Options.Services is given, and plain
	// are the other functions.
	built  int
	plain  []ast.Expr
	builds []built
}

// read finds what a package asks for and registers, but for what is in a file of skipped.
func read(pass *analysis.Pass, skipped testfile.Files) (r reading) {
	// known are the names of Registrar.Services and of laravel.Options.Services
	// where what they are given is read. Any other use of them may register
	// anything.
	known := map[*ast.Ident]bool{}
	give := func(id *ast.Ident, value ast.Expr) {
		option := program.Option(pass.TypesInfo, id) == "Services"
		switch {
		case option && buildsServices(pass.TypesInfo, value):
			known[id] = true
			r.built++
		case option && isFunction(pass.TypesInfo, value):
			known[id] = true
			r.plain = append(r.plain, value)
		}
	}
	// in is the declaration of the package that has the node.
	var in ast.Decl
	inspected := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	inspected.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.GenDecl)(nil), (*ast.KeyValueExpr)(nil), (*ast.AssignStmt)(nil), (*ast.CallExpr)(nil), (*ast.Ident)(nil)}, func(n ast.Node) {
		if skipped.Has(n.Pos()) {
			return
		}
		if decl, ok := n.(ast.Decl); ok && (in == nil || in.End() < n.Pos()) {
			in = decl
		}
		switch n := n.(type) {
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok {
				give(id, n.Value)
			}
		case *ast.AssignStmt:
			for i, target := range n.Lhs {
				if field, ok := ast.Unparen(target).(*ast.SelectorExpr); ok && len(n.Lhs) == len(n.Rhs) {
					give(field.Sel, n.Rhs[i])
				}
			}
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(pass.TypesInfo, n)
			if fn == nil || fn.FullName() != registrar {
				return
			}
			known[ast.Unparen(n.Fun).(*ast.SelectorExpr).Sel] = true
			// A method expression is given the registrar first.
			r.fact.register(pass.TypesInfo.TypeOf(n.Args[len(n.Args)-1]))
		case *ast.Ident:
			if known[n] {
				return
			}
			switch obj := pass.TypesInfo.Uses[n].(type) {
			case *types.Var:
				if obj.Name() == "Services" && obj.Pkg().Path() == laravel {
					r.fact.Unknown = true
				}
			case *types.Func:
				switch name := obj.FullName(); {
				case name == laravel+".ServicesOf":
					argument := argumentOf(pass.TypesInfo, n)
					r.open = r.open || isParameter(argument)
					if asked, ok := nameOf(argument); ok {
						r.fact.Asked = append(r.fact.Asked, asked)
						r.asks = append(r.asks, ask{asked, in})
					}
				case name == laravel+".Builder":
					r.fact.register(types.NewPointer(argumentOf(pass.TypesInfo, n)))
				case name == laravel+".BuildServices":
					kept := keptAs(argumentOf(pass.TypesInfo, n))
					r.fact.register(kept)
					r.builds = append(r.builds, built{n, kept})
				case name == registrar || mayBeRegistrars(obj):
					r.fact.Unknown = true
				}
			}
		}
	})

	return r
}

// isFunction reports whether e is written as a function, or names one.
func isFunction(info *types.Info, e ast.Expr) bool {
	_, literal := ast.Unparen(e).(*ast.FuncLit)

	return literal || table.Function(info, e) != nil
}

// isParameter reports whether t is a type parameter, or a pointer to one.
func isParameter(t types.Type) bool {
	switch t := types.Unalias(t).(type) {
	case *types.Pointer:
		return isParameter(t.Elem())
	case *types.TypeParam:
		return true
	}

	return false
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
// as a type parameter, or a type declared in a function, it returns false.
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
		// error has no package.
		if obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() {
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

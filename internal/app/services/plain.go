// The reports on functions that give an application its services without
// laravel.BuildServices, which are in a program.
//
//declscope:namespace services

package services

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// A Program holds what a package and all those that it imports do with the services of an
// application. A driver gives a package only the facts of its direct imports, so each has the
// rest too.
type Program struct{ Packages []Package }

// AFact marks Program as an analysis fact.
func (*Program) AFact() {}

// A Package is what one package does with services, but for its tests.
type Package struct {
	Path     string
	Services Fact
	Asks     []Ask
	// Open is whether it asks for a type that its caller chooses.
	Open bool
	// Called are the functions with an Ask that it names, of any package.
	Called []string
	// Built counts the laravel.BuildServices that it gives laravel.Options.Services.
	Built     int
	Plain     []Plain
	Functions []Function
}

// An Ask is a type that laravel.ServicesOf is certain to be asked for once the function Func
// runs, or, for "", in code that isn't in a function that others name.
type Ask struct{ Type, Func string }

// A Plain is a function that is given as laravel.Options.Services and isn't of
// laravel.BuildServices. In are the functions and variables of the package that hold the
// options.
type Plain struct {
	Function
	In []string
}

// A Function is one that returns services of one type, or only the Name of one that a Plain
// is given.
type Function struct {
	// Name is "" for a literal.
	Name string
	// Kept is the type, and Near those that ServicesOf doesn't take it for.
	Kept string
	Near []Near
	// Place is where it first returns, in the package Path.
	Path, Place string
	at          token.Pos
}

// A Near is a type that code may ask for in place of the one that a function returns, with
// what ServicesOf then panics with. Methods is whether it has any.
type Near struct {
	Type, Words string
	Methods     bool
}

// PlainAnalyzer records the Program of each package, and gives its reports. They are in the
// program, package main, which has all the others below it: only there it is known that no
// package registers services of the type asked for.
var PlainAnalyzer = &analysis.Analyzer{
	Name:       "laravelplainservices",
	Doc:        "find the functions that give an application services of another type than the program asks for",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	FactTypes:  []analysis.Fact{(*Program)(nil)},
	ResultType: reflect.TypeFor[program.Reports](),
	Run:        func(pass *analysis.Pass) (any, error) { return checkPlain(pass), nil },
}

func checkPlain(pass *analysis.Pass) program.Reports {
	if program.ReadsOptions(pass.Pkg) {
		return nil
	}
	packages := map[string]Package{}
	for _, f := range program.Facts(pass) {
		for _, p := range f.Fact.(*Program).Packages {
			packages[p.Path] = p
		}
	}
	// A package that never meets the framework only passes on what its imports say.
	if pathvalue.Reaches(pass.Pkg) {
		if p := packageOf(pass, packages); !reflect.DeepEqual(p, Package{Path: p.Path}) {
			packages[p.Path] = p
		}
	}
	if len(packages) == 0 {
		return nil
	}
	fact := &Program{slices.SortedFunc(maps.Values(packages), func(a, b Package) int { return strings.Compare(a.Path, b.Path) })}
	pass.ExportPackageFact(fact)
	main := program.Main(pass.Pkg)
	if main == nil {
		return nil
	}
	whole := Fact{Registered: own}
	fn := fact.plain(pass)
	asked := fact.asked()
	for _, p := range fact.Packages {
		whole.add(p.Services)
		whole.Unknown = whole.Unknown || p.Open
	}
	if fn == nil || whole.Unknown {
		return nil
	}
	var reports program.Reports
	for _, near := range fn.Near {
		if !asked[near.Type] || !whole.lacks(near.Type, fn.Kept, near.Methods) {
			continue
		}
		switch {
		case fn.Path == pass.Pkg.Path():
			reports = append(reports, analysis.Diagnostic{Pos: fn.at, Message: near.Words})
		case hint.Ours(pass, types.NewPackage(fn.Path, "")):
			reports = append(reports, analysis.Diagnostic{Pos: main.Pos(), Message: hint.Add(near.Words, "returned at "+fn.Place)})
		}
	}

	return reports
}

// plain gives the function that builds the services of the program's application, or nil when
// it isn't a Plain, or when it isn't certain: the program has options with other services, for
// another application, or holds these options in code that package main doesn't name.
func (f *Program) plain(pass *analysis.Pass) *Function {
	var all []Plain
	var from string
	functions := map[string]Function{}
	for _, p := range f.Packages {
		if p.Built > 0 {
			return nil
		}
		for _, plain := range p.Plain {
			from = p.Path
			all = append(all, plain)
		}
		for _, fn := range p.Functions {
			functions[fn.Name] = fn
		}
	}
	if len(all) != 1 {
		return nil
	}
	named := program.Names(pass)
	if from != pass.Pkg.Path() && !slices.ContainsFunc(all[0].In, func(name string) bool { return named[from+"."+name] }) {
		return nil
	}
	fn := all[0].Function
	if fn.Name != "" {
		fn = functions[fn.Name]
	}
	if fn.Kept == "" {
		return nil
	}

	return &fn
}

// asked gives the types that the program asks for, but for those of functions that nothing
// names, such as a From that only another application needs.
func (f *Program) asked() map[string]bool {
	called := map[string]bool{"": true}
	for _, p := range f.Packages {
		for _, name := range p.Called {
			called[name] = true
		}
	}
	types := map[string]bool{}
	for _, p := range f.Packages {
		for _, ask := range p.Asks {
			if called[ask.Func] {
				types[ask.Type] = true
			}
		}
	}

	return types
}

// packageOf reads the package, whose imports are among packages.
func packageOf(pass *analysis.Pass, packages map[string]Package) Package {
	tests := testfile.Of(pass)
	r := read(pass, tests)
	p := Package{Path: pass.Pkg.Path(), Services: r.fact, Open: r.open, Built: r.built}
	for _, ask := range r.asks {
		if !recovers(pass.TypesInfo, ask.in) {
			p.Asks = append(p.Asks, Ask{ask.name, calledAs(pass, ask.in)})
		}
	}
	p.Called = calledOf(pass, tests, append(slices.Collect(maps.Values(packages)), p))
	for _, e := range r.plain {
		in := program.Holders(pass, func(n ast.Node) bool { return n == e })
		if literal, ok := ast.Unparen(e).(*ast.FuncLit); ok {
			p.Plain = append(p.Plain, Plain{returned(pass, literal.Type, literal.Body), in})
		} else {
			p.Plain = append(p.Plain, Plain{Function{Name: table.Function(pass.TypesInfo, e).FullName()}, in})
		}
	}
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			decl, ok := decl.(*ast.FuncDecl)
			if !ok || decl.Body == nil || tests.Has(decl.Pos()) {
				continue
			}
			object := pass.TypesInfo.Defs[decl.Name].(*types.Func)
			if !buildsAny(object.Signature()) {
				continue
			}
			if fn := returned(pass, decl.Type, decl.Body); fn.Kept != "" {
				fn.Name = object.FullName()
				p.Functions = append(p.Functions, fn)
			}
		}
	}

	return p
}

// calledAs is the name by which others call the function decl, or "" for one that Go or a type
// calls, and for a variable.
func calledAs(pass *analysis.Pass, decl ast.Decl) string {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv != nil || fn.Name.Name == "init" || fn.Name.Name == "main" {
		return ""
	}

	return pass.Pkg.Path() + "." + fn.Name.Name
}

// recovers reports whether decl may recover from a panic, as one that asks whether there are
// services of a type.
func recovers(info *types.Info, decl ast.Decl) (found bool) {
	ast.Inspect(decl, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		found = found || ok && info.Uses[id] == types.Universe.Lookup("recover")

		return !found
	})

	return found
}

// calledOf gives the functions with an Ask in packages that the package names, but for its
// tests.
func calledOf(pass *analysis.Pass, tests testfile.Files, packages []Package) []string {
	asking := map[string]bool{}
	for _, p := range packages {
		for _, ask := range p.Asks {
			asking[ask.Func] = true
		}
	}
	if len(asking) == 0 {
		return nil
	}
	called := map[string]bool{}
	for id, object := range pass.TypesInfo.Uses {
		if fn, ok := object.(*types.Func); ok && !tests.Has(id.Pos()) && asking[fn.FullName()] {
			called[fn.FullName()] = true
		}
	}

	return slices.Sorted(maps.Keys(called))
}

// buildsAny reports whether a function may be given as laravel.Options.Services, but for
// what its first parameter is.
func buildsAny(s *types.Signature) bool {
	return s.Params().Len() == 2 && typename.Is(s.Params().At(1).Type(), "*"+laravel+".App") &&
		s.Results().Len() == 1 && typename.Is(s.Results().At(0).Type(), "any")
}

// returned reads the type of the services that a function returns. It has no Kept when the
// function may return two types, nil, or what an interface holds, or names its result, which
// other code may change.
func returned(pass *analysis.Pass, signature *ast.FuncType, body *ast.BlockStmt) Function {
	var first ast.Expr
	one := signature.Results.List[0].Names == nil
	ast.Inspect(body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if !one {
				return false
			}
			if first == nil {
				first = n.Results[0]
			}
			one = types.Identical(pass.TypesInfo.TypeOf(first), pass.TypesInfo.TypeOf(n.Results[0]))
		}

		return true
	})
	if !one || first == nil || pass.TypesInfo.Types[first].IsNil() {
		return Function{}
	}
	kept := pass.TypesInfo.TypeOf(first)
	name, ok := nameOf(kept)
	if !ok || types.IsInterface(kept) {
		return Function{}
	}
	fn := Function{Kept: name, Path: pass.Pkg.Path(), Place: program.Place(pass, first.Pos()), at: first.Pos()}
	for _, t := range near(kept) {
		near, _ := nameOf(t)
		fn.Near = append(fn.Near, Near{near, words(kept, t, false), methodical(t)})
	}

	return fn
}

// Package named reports the URL of a named route that is built without a
// parameter that the route needs. go.laravel.com/urls returns an error for it.
// Line numbers are those of go.laravel.com v0.5.0.
//
// The call and the route may be in two packages, so a package's routes are a
// fact, which the packages that import it read. A call in a package that the
// routes' package imports, as most handlers are, isn't compared with them.
//
// A function that registers routes doesn't show the prefix of names that its
// router has. With one, its routes have other names, and another route of the
// application may have the name that the call gives. So only the routes of a
// function that the application itself gives its router to count. That router
// adds nothing to a name (router.go:22-55).
package named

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

	"github.com/mpyw/laravel-go-lint/internal/route/params"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
)

// missing is the framework's words (urls/urls.go:450 and :479, in :341 and
// :348), without its package's prefix.
const missing = "route %q: missing the %q parameter"

// A Fact holds the named routes of a package and of all those it imports. A
// driver gives a package only the facts of its direct imports, so each fact
// has the rest too.
type Fact struct {
	Packages []Package
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string {
	routes := 0
	for _, p := range f.Packages {
		routes += len(p.Routes)
	}

	return fmt.Sprintf("%d named routes", routes)
}

// A Package is what one package says of named routes.
type Package struct {
	Path string
	// Given are the functions that the package hands to an application, which
	// gives them its router.
	Given  []Given
	Routes []Route
}

// Given is a function that an application gives its router to. Test is
// whether a test hands it over.
type Given struct {
	Function string
	Test     bool
}

// A Route is a route's name, and the parameters that its URL needs. Function
// is the function that is certain to register it on the router that it is
// given. When it is "", or a function that no application is known to give its
// router to, the route may not be registered, or its parameters may be others,
// and the name is only the end of the route's, "" when it isn't a constant.
// Test is whether the route is in a test.
type Route struct {
	Name     string
	Needs    []string
	Function string
	Test     bool
}

// Analyzer records the Fact of each package, and gives it.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelroutes",
	Doc:        "find the named routes that packages register on an application's router",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return gather(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[*Fact](),
}

// Run reports each call that leaves out a parameter that every known route of
// its name needs.
func Run(pass *analysis.Pass) {
	fact := pass.ResultOf[Analyzer].(*Fact)
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		name, given, ok := params.Given(pass.TypesInfo, call)
		if !ok {
			return
		}
		if param := fact.lacks(name, given, inTest(pass, call.Pos())); param != "" {
			pass.ReportRangef(call, missing, name, param)
		}
	})
}

// gather puts a package's routes together with those of its imports.
func gather(pass *analysis.Pass) *Fact {
	packages := map[string]Package{}
	for _, f := range pass.AllPackageFacts() {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	if own := read(pass); len(own.Given)+len(own.Routes) > 0 {
		packages[own.Path] = own
	}
	fact := &Fact{}
	if len(packages) == 0 {
		return fact
	}
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		fact.Packages = append(fact.Packages, packages[path])
	}
	pass.ExportPackageFact(fact)

	return fact
}

// lacks returns the first parameter that every route of a name needs and
// given doesn't have, or "". A test may build an application of its own, so
// what is in tests counts only for a call in a test.
//
// Two applications of one module may each have a route of the name, so it
// also returns "" when another route may have it.
func (f *Fact) lacks(name string, given map[string]bool, test bool) string {
	certain := map[string]bool{}
	for _, p := range f.Packages {
		for _, g := range p.Given {
			certain[g.Function] = certain[g.Function] || test || !g.Test
		}
	}
	var lacking []string
	found := false
	for _, p := range f.Packages {
		for _, r := range p.Routes {
			if r.Test && !test || !strings.HasSuffix(name, r.Name) {
				continue
			}
			if !certain[r.Function] {
				return ""
			}
			if r.Name != name {
				continue
			}
			if !found {
				found, lacking = true, r.Needs
			}
			lacking = slices.DeleteFunc(slices.Clone(lacking), func(param string) bool {
				return given[param] || !slices.Contains(r.Needs, param)
			})
		}
	}
	if len(lacking) == 0 {
		return ""
	}

	return lacking[0]
}

// read reads a package's named routes. Those of the framework's own packages
// aren't read: resource.go names the routes of a Resource, which Name can't
// tell.
func read(pass *analysis.Pass) Package {
	p := Package{Path: pass.Pkg.Path()}
	if p.Path == laravel || strings.HasPrefix(p.Path, laravel+"/") {
		return p
	}
	// functions has the function that each parameter of a function is given
	// to.
	functions := map[*types.Var]string{}
	own := func(fn *ast.FuncType, name string) {
		for _, field := range fn.Params.List {
			for _, id := range field.Names {
				if v, ok := pass.TypesInfo.Defs[id].(*types.Var); ok {
					functions[v] = name
				}
			}
		}
	}
	hand := func(e ast.Expr) {
		var id *ast.Ident
		name := ""
		switch e := ast.Unparen(e).(type) {
		case *ast.FuncLit:
			name = fmt.Sprintf("%s#%d", p.Path, len(p.Given))
			own(e.Type, name)
		case *ast.Ident:
			id = e
		case *ast.SelectorExpr:
			id = e.Sel
		}
		if fn, ok := pass.TypesInfo.Uses[id].(*types.Func); ok {
			name = fn.FullName()
		}
		if name != "" {
			p.Given = append(p.Given, Given{name, inTest(pass, e.Pos())})
		}
	}

	type naming struct {
		at    ast.Expr
		names []string
	}
	var namings []naming
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func); ok {
				own(n.Type, fn.FullName())
			}
		case *ast.CompositeLit:
			if types.TypeString(types.Unalias(pass.TypesInfo.TypeOf(n)), nil) != laravel+".Routes" {
				return
			}
			for _, e := range n.Elts {
				if pair, ok := e.(*ast.KeyValueExpr); ok {
					e = pair.Value
				}
				hand(e)
			}
		case *ast.CallExpr:
			if fn := typeutil.StaticCallee(pass.TypesInfo, n); fn != nil && strings.HasPrefix(fn.FullName(), registrar) {
				for _, e := range n.Args {
					hand(e)
				}
			}
			if at, names := namesOf(pass.TypesInfo, n); at != nil {
				namings = append(namings, naming{at, names})
			}
		}
	})
	if len(namings) == 0 {
		return p
	}

	known := map[ast.Expr]bool{}
	tables, _ := table.Of(pass)
	for _, t := range tables {
		for _, r := range t.Routes {
			if r.Name != "" {
				known[r.Named] = true
				p.Routes = append(p.Routes, Route{r.Name, r.Needs, functions[r.Router], inTest(pass, r.Named.Pos())})
			}
		}
	}
	for _, n := range namings {
		if known[n.at] {
			continue
		}
		for _, name := range n.names {
			p.Routes = append(p.Routes, Route{Name: name, Test: inTest(pass, n.at.Pos())})
		}
	}

	return p
}

const (
	laravel = "go.laravel.com"
	// An application gives its router to the functions that a
	// laravel.Routes holds, and to those that a package gives to the
	// methods of its *laravel.Registrar.
	registrar = "(*go.laravel.com.Registrar)."
)

// actions are the ends of the names of the routes that Resource and Singleton
// register (routing/resource.go:57-63, :97-102).
var actions = []string{"index", "create", "store", "show", "edit", "update", "destroy"}

// namesOf returns the argument by which a call names routes, and the ends of
// the names that they may have, or nil for a call that names none.
func namesOf(info *types.Info, call *ast.CallExpr) (at ast.Expr, names []string) {
	if method, _ := registration.RouteMethod(info, call); method == "Name" {
		name, _ := registration.Text(info, call.Args[0])

		return call.Args[0], []string{name}
	}
	method, _ := registration.RouterMethod(info, call)
	if method != "Resource" && method != "Singleton" {
		return nil, nil
	}
	resource, _ := registration.Text(info, call.Args[0])
	for _, action := range actions {
		names = append(names, strings.Trim(resource, "/")+"."+action)
	}

	return call.Args[0], names
}

func inTest(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.Position(pos).Filename, "_test.go")
}

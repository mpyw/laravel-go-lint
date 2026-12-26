// Package named reports the URL of a named route that is built without a
// parameter that the route needs. go.laravel.com/urls returns an error for it.
// Line numbers are those of go.laravel.com v0.5.0.
//
// The call and the route may be in two packages, so a package's routes and
// calls are a fact, which the packages that import it read. A call that sees
// the route is reported where it is. Most handlers don't: the package of the
// routes imports them. Their calls are reported at the route's name.
//
// A function that registers routes doesn't show the prefix of names that its
// router has. With one, its routes have other names, and another route of the
// application may have the name that the call gives. So only the routes of a
// function that the application itself gives its router to count. That router
// adds nothing to a name (router.go:22-55).
//
//declscope:core
package named

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/params"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

// missing is the framework's words (urls/urls.go:450 and :479), and ofRoute
// those around them (:341, :348), without its package's prefix.
const (
	missing = "missing the %q parameter"
	ofRoute = "route %q: "
)

// A Fact holds what a package and all those it imports say of named routes. A
// driver gives a package only the facts of its direct imports, so each fact
// has the rest too.
type Fact struct {
	Packages []Package
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string {
	routes, calls := 0, 0
	for _, p := range f.Packages {
		routes += len(p.Routes)
		calls += len(p.Calls)
	}

	return fmt.Sprintf("%d named routes, %d calls", routes, calls)
}

// A Package is what one package says of named routes.
type Package struct {
	Path string
	// Given are the functions that the package hands to an application, which
	// gives them its router.
	Given []Given
	// Shaped are the functions that it declares in the shape that an
	// application takes, and Used are those of any package that it calls
	// itself, or uses as a value.
	Shaped, Used []string
	// Prefixes are the prefixes of names that it gives routers, with "" for
	// one that isn't a constant.
	Prefixes []string
	Routes   []Route
	Calls    []Call
	// Reported are the calls, of any package, that it has a report on.
	Reported []Call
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
	// Open is whether the name isn't a constant.
	Open bool
	// Page is set for a route that auth's emails link to.
	Page *Page
	// at is the name in the source.
	//
	//declscope:shared // pages.go reports a route there
	at ast.Expr
}

// A Call builds the URL of the route Name outside a test. Params are those it
// gives, when Read says that they are all known.
type Call struct {
	Name   string
	Params string
	Read   bool
	// Package, File, and Line are its place, on any machine.
	Package, File string
	Line          int
}

func (c Call) String() string { return fmt.Sprintf("%s/%s:%d", c.Package, c.File, c.Line) }

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// A Result is what the analyzer gives of a package: the reports on calls, and those on the
// routes that auth's emails link to.
type Result struct {
	Calls, Pages Reports
}

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelroutes",
	Doc:        "find the named routes that packages register on an application's router, and the calls that build their URLs",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Result](),
}

// Run reports each call that leaves out a parameter that every known route of
// its name needs, at the call, or at the route for a call of a package that the
// route's imports.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Result).Calls {
		pass.Report(d)
	}
}

// RunPages reports each route that auth's emails link to and that lacks a parameter that
// the links fill, where a laravel.Routes or a Registrar is given the function that
// registers it.
func RunPages(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Result).Pages {
		pass.Report(d)
	}
}

// check compares the calls and the routes of a package and its imports, and
// exports the Fact.
func check(pass *analysis.Pass) Result {
	own, calls, handovers := read(pass)
	// The program has what its own files import. A test is built with what the tests import
	// too, so a call in one is compared with the routes of all.
	fact := gather(program.Facts(pass), own)
	tested := gather(pass.AllPackageFacts(), own)

	var reports Reports
	certain := map[bool]map[string]bool{false: fact.certain(false), true: tested.certain(true)}
	seen := map[bool]*Fact{false: fact, true: tested}
	for _, c := range calls {
		if param := seen[c.test].lacks(c.Call, certain[c.test], c.test); param != "" {
			reports = append(reports, analysis.Diagnostic{Pos: c.at.Pos(), End: c.at.End(), Message: fmt.Sprintf(ofRoute+missing, c.Name, param)})
			if !c.test {
				own.Reported = append(own.Reported, c.Call)
			}
		}
	}
	named := map[string]bool{}
	for _, r := range own.Routes {
		if r.Test || named[r.Name] {
			continue
		}
		named[r.Name] = true
		message, below := fact.below(own.Path, r, certain[false])
		if len(below) > 0 {
			reports = append(reports, analysis.Diagnostic{Pos: r.at.Pos(), End: r.at.End(), Message: message})
			own.Reported = append(own.Reported, below...)
		}
	}

	pages := pagesLacking(fact, own.Path, handovers)

	fact.Packages[slices.IndexFunc(fact.Packages, func(p Package) bool { return p.Path == own.Path })] = own
	fact.Packages = slices.DeleteFunc(fact.Packages, func(p Package) bool {
		return len(p.Given)+len(p.Used)+len(p.Prefixes)+len(p.Routes)+len(p.Calls) == 0
	})
	if len(fact.Packages) > 0 {
		pass.ExportPackageFact(fact)
	}

	return Result{reports, pages}
}

// gather returns a Fact of own and of the packages that facts hold, sorted by path.
func gather(facts []analysis.PackageFact, own Package) *Fact {
	packages := map[string]Package{}
	for _, f := range facts {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	packages[own.Path] = own
	fact := &Fact{}
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		fact.Packages = append(fact.Packages, packages[path])
	}

	return fact
}

// below returns the report on the calls of other packages that leave out a
// parameter of r, which the package at path registers, and those calls. No
// call that another package reports is among them.
func (f *Fact) below(path string, r Route, certain map[string]bool) (message string, calls []Call) {
	var reported []Call
	for _, p := range f.Packages {
		reported = append(reported, p.Reported...)
	}
	places := map[string][]string{}
	for _, p := range f.Packages {
		for _, c := range p.Calls {
			if p.Path == path || c.Name != r.Name || slices.Contains(reported, c) {
				continue
			}
			if param := f.lacks(c, certain, false); param != "" {
				places[param] = append(places[param], c.String())
				calls = append(calls, c)
			}
		}
	}
	var parts []string
	for _, param := range r.Needs {
		if at := slices.Compact(places[param]); len(at) == 1 {
			parts = append(parts, fmt.Sprintf(missing+", in the call at %s", param, at[0]))
		} else if len(at) > 1 {
			parts = append(parts, fmt.Sprintf(missing+", in the calls at %s", param, strings.Join(at, ", ")))
		}
	}

	return fmt.Sprintf(ofRoute, r.Name) + strings.Join(parts, "; "), calls
}

// certain are the functions that an application gives its router to: those
// that a package is seen to hand over, and those of the shape that it takes
// that no package is seen to use in any way. A test may build an
// application of its own, so what a test hands over counts only for a call in
// a test.
//
// Another package may still give one of that shape a router with a prefix of
// names, as in admin.Routes(route.Name("admin."), cfg). The calls tell: one to
// admin.home, which no route is known to have, beside its route home. So does
// one of urls.Has.
func (f *Fact) certain(test bool) map[string]bool {
	given, shaped := map[string]bool{}, map[string]bool{}
	for _, p := range f.Packages {
		for _, g := range p.Given {
			given[g.Function] = given[g.Function] || test || !g.Test
		}
		for _, function := range p.Shaped {
			shaped[function] = true
		}
	}
	for _, p := range f.Packages {
		for _, function := range p.Used {
			delete(shaped, function)
		}
	}
	prefixed := map[string]bool{}
	for _, p := range f.Packages {
		for _, c := range p.Calls {
			for _, function := range f.prefixed(c.Name, given, shaped) {
				prefixed[function] = true
			}
		}
	}
	for function := range shaped {
		given[function] = given[function] || !prefixed[function]
	}

	return given
}

// prefixed are the functions of shaped whose router has a prefix of names, as
// name tells: it ends in the name of a route, and no route is known that may
// have the whole. A route that isn't certain on such a router, such as one of a
// Resource or of a helper, may have a prefix that a package gives a router. When
// none does that, any of the functions may be the one that has the route.
func (f *Fact) prefixed(name string, given, shaped map[string]bool) (functions []string) {
	var prefixes []string
	for _, p := range f.Packages {
		prefixes = append(prefixes, p.Prefixes...)
	}
	for _, p := range f.Packages {
		for _, r := range p.Routes {
			start, ends := strings.CutSuffix(name, r.Name)
			switch {
			case r.Test || !ends:
			case start == "" || r.Open:
				return nil
			case given[r.Function] || shaped[r.Function]:
				functions = append(functions, r.Function)
			case slices.Contains(prefixes, "") || joins(start, prefixes):
				return nil
			default:
				functions = slices.AppendSeq(functions, maps.Keys(shaped))
			}
		}
	}

	return functions
}

// joins reports whether s is some of parts, one after the other.
func joins(s string, parts []string) bool {
	return s == "" || slices.ContainsFunc(parts, func(part string) bool {
		rest, ok := strings.CutPrefix(s, part)

		return ok && joins(rest, parts)
	})
}

// lacks returns the first parameter that every route of a call's name needs
// and the call doesn't give, or "".
//
// Two applications of one module may each have a route of the name, so it
// also returns "" when another route may have it.
func (f *Fact) lacks(c Call, certain map[string]bool, test bool) string {
	if !c.Read {
		return ""
	}
	given := strings.Split(c.Params, ",")
	var lacking []string
	found := false
	for _, p := range f.Packages {
		for _, r := range p.Routes {
			if r.Test && !test || !strings.HasSuffix(c.Name, r.Name) {
				continue
			}
			if !certain[r.Function] {
				return ""
			}
			if r.Name != c.Name {
				continue
			}
			if !found {
				found, lacking = true, r.Needs
			}
			lacking = slices.DeleteFunc(slices.Clone(lacking), func(param string) bool {
				return slices.Contains(given, param) || !slices.Contains(r.Needs, param)
			})
		}
	}
	if len(lacking) == 0 {
		return ""
	}

	return lacking[0]
}

// An ownCall is a call of the package itself, also one in a test.
type ownCall struct {
	Call
	at   *ast.CallExpr
	test bool
}

// read reads a package's named routes and its calls. Those of the framework's
// own packages aren't read: resource.go names the routes of a Resource, which
// Name can't tell. A package that doesn't reach the framework has none.
func read(pass *analysis.Pass) (p Package, calls []ownCall, handovers []pagesHandover) {
	p.Path = pass.Pkg.Path()
	if p.Path == laravel || strings.HasPrefix(p.Path, laravel+"/") || !pathvalue.Reaches(pass.Pkg) {
		return p, nil, nil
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
	// handed is the name of the function that hand was last given, or "".
	var handed string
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
		handed = name
	}

	type naming struct {
		at    ast.Expr
		names []string
		open  bool
	}
	var namings []naming
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.CompositeLit)(nil), (*ast.CallExpr)(nil), (*ast.Ident)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.FuncDecl:
			if fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func); ok {
				own(n.Type, fn.FullName())
				if takesRouter(fn) {
					p.Shaped = append(p.Shaped, fn.FullName())
				}
			}
		case *ast.Ident:
			// What a test does with a function doesn't tell what the
			// program does.
			if fn, ok := pass.TypesInfo.Uses[n].(*types.Func); ok && takesRouter(fn) && !inTest(pass, n.Pos()) {
				p.Used = append(p.Used, fn.FullName())
			}
		case *ast.CompositeLit:
			if !typename.Is(pass.TypesInfo.TypeOf(n), laravel+".Routes") {
				return
			}
			prefixes := pagesPrefixes(pass, n)
			for i, e := range n.Elts {
				field := pass.TypesInfo.TypeOf(n).Underlying().(*types.Struct).Field(i).Name()
				if pair, ok := e.(*ast.KeyValueExpr); ok {
					field = pair.Key.(*ast.Ident).Name
					e = pair.Value
				}
				hand(e)
				if prefix, ok := prefixes[field]; ok && handed != "" && !inTest(pass, e.Pos()) {
					handovers = append(handovers, pagesHandover{e, handed, prefix})
				}
			}
		case *ast.CallExpr:
			if fn := typeutil.StaticCallee(pass.TypesInfo, n); fn != nil && strings.HasPrefix(fn.FullName(), registrar) {
				for _, e := range n.Args {
					hand(e)
					// The application's APIPrefix, which a package doesn't see,
					// is before the paths of its API routes.
					if method := fn.Name(); (method == "Web" || method == "Bare") && handed != "" && !inTest(pass, e.Pos()) {
						handovers = append(handovers, pagesHandover{e, handed, ""})
					}
				}
			}
			if method, _ := registration.RouterMethod(pass.TypesInfo, n); method == "Name" && !inTest(pass, n.Pos()) {
				prefix, _ := registration.Text(pass.TypesInfo, n.Args[0])
				p.Prefixes = append(p.Prefixes, prefix)
			}
			if at, names := namesOf(pass.TypesInfo, n); at != nil {
				_, constant := registration.Text(pass.TypesInfo, at)
				namings = append(namings, naming{at, names, !constant})
			}
			if name, given, ok := params.Given(pass.TypesInfo, n); name != "" {
				place := pass.Fset.Position(n.Pos())
				maps.DeleteFunc(given, func(_ string, has bool) bool { return !has })
				calls = append(calls, ownCall{Call{name, strings.Join(slices.Sorted(maps.Keys(given)), ","), ok, p.Path, filepath.Base(place.Filename), place.Line}, n, inTest(pass, n.Pos())})
			}
		}
	})
	slices.SortStableFunc(calls, func(a, b ownCall) int { return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line)) })
	for _, c := range calls {
		if !c.test {
			p.Calls = append(p.Calls, c.Call)
		}
	}
	if len(namings) == 0 {
		return p, calls, handovers
	}

	known := map[ast.Expr]bool{}
	for _, t := range table.Of(pass).Tables {
		for _, r := range t.Routes {
			if r.Name != "" {
				known[r.Named] = true
				p.Routes = append(p.Routes, Route{Name: r.Name, Needs: r.Needs, Function: functions[r.Router], Test: inTest(pass, r.Named.Pos()), Page: pagesOf(pass, r), at: r.Named})
			}
		}
	}
	for _, n := range namings {
		if known[n.at] {
			continue
		}
		for _, name := range n.names {
			p.Routes = append(p.Routes, Route{Name: name, Test: inTest(pass, n.at.Pos()), Open: n.open})
		}
	}

	return p, calls, handovers
}

// takesRouter reports whether a function has the one shape of those that an
// application gives its router to: the fields Web, API, and Bare of
// laravel.Routes (laravel.go:376-387).
func takesRouter(fn *types.Func) bool {
	params := fn.Signature().Params()

	return fn.Signature().Results().Len() == 0 && params.Len() == 2 &&
		typename.Is(params.At(0).Type(), "*"+laravel+"/routing.Router") && typename.Is(params.At(1).Type(), "*"+laravel+"/config.Config")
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

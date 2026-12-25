// Package handler reports a route's handler that reads a parameter that the route doesn't
// have, as model.FromRoute[Order](r) does on /orders/{id}: it reads "order", which is always
// empty, so every request gets a 404.
//
// The path of a route, what its handler reads, and where an application is given the
// function that registers it are most often in three packages. So what each package says is
// a fact, and the report is on the package that gives the application its routes, where all
// of them are known. A function that registers routes doesn't show the prefix that its
// router has, which may have the parameter.
//
// A handler that a program uses in any other way than to register a route that is known may
// have a route with the parameter, so it isn't reported. Neither is one of a program that
// sets a parameter itself. Line numbers are those of go.laravel.com v0.5.0.
package handler

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
)

const laravel = "go.laravel.com"

// A Fact holds what a package and all those it imports say of handlers. A driver gives a
// package only the facts of its direct imports, so each fact has the rest too.
type Fact struct{ Packages []Package }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Package is what one package says outside its tests.
type Package struct {
	Path string
	// Given are the functions that it hands to an application, which gives them its
	// router, and Passed those that it calls with a router.
	Given, Passed []Mount
	Routes        []Route
	// Loose are the handlers, and the functions that take a router, that it uses in
	// any other way.
	Loose   []string
	Readers []Reader
}

// A Mount gives To a router whose routes have a domain and a path in front. To is the slot of a
// function, or the handler of a Route. The router is that of the slot From, which may add to
// both. When that is "", nothing more is added, unless the router is Unknown.
type Mount struct {
	To, From     string
	Domain, Path string
	Unknown      bool
}

// A Route is one that is certain to be registered. Package is the one that registers it.
type Route struct {
	Mount
	Methods []string
	Package string
	// Place is where the route is, on any machine. Only the package that registers it may
	// use at.
	Place string
	at    ast.Expr
}

// A Reader is a function that reads parameters of the request that it is given.
type Reader struct {
	Name string
	// Words are how a report names it, and Package is the name of its package.
	Words, Package string
	Literal        bool
	Reads          []Read
	// Certain is whether each call of it makes all of its reads, and needs what they
	// give. Then a handler that gives it the request makes them.
	Certain bool
}

// A Read is a read of the parameter Name.
type Read struct {
	Name string
	// Func is the name of the function that reads it, such as FromRoute.
	Func string
	// Place is where the read is, on any machine.
	Place string
	// Model is the name that FromRoute infers from the model, and ByID whether it finds
	// one by its ID.
	Model string
	ByID  bool
	// Below is whether the read is in a function that the handler calls.
	Below bool
}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelhandlers",
	Doc:        "find the handlers of routes, and the parameters that they read",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, pathvalue.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each parameter that a handler reads and none of its routes has, at the route
// of the package, or where it gives an application the function of another package that
// registers the route.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) Reports {
	// Where a program sets a parameter, a handler may read one that no route has.
	if pass.ResultOf[pathvalue.Analyzer].(bool) || pass.Pkg.Path() == laravel || strings.HasPrefix(pass.Pkg.Path(), laravel+"/") {
		return nil
	}
	packages := map[string]Package{}
	for _, f := range pass.AllPackageFacts() {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	r := &reading{pass: pass, imported: map[string]Reader{}, declared: map[*types.Func]*ast.FuncDecl{}, slots: map[*types.Var]string{}, known: map[*ast.Ident]bool{}, found: map[string]Reader{}}
	for _, p := range packages {
		for _, reader := range p.Readers {
			r.imported[reader.Name] = reader
		}
	}
	own, places := r.read()
	packages[own.Path] = own
	fact := &Fact{}
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		p := packages[path]
		if len(p.Given)+len(p.Passed)+len(p.Routes)+len(p.Loose)+len(p.Readers) > 0 {
			fact.Packages = append(fact.Packages, p)
		}
	}
	if len(fact.Packages) > 0 {
		pass.ExportPackageFact(fact)
	}

	return fact.reports(own, places)
}

// A cause is the package that gives a router its routes, and the place in its Given, or in its
// Passed, which follow those, or -1 for a router that the function of the route makes.
type cause struct {
	path string
	at   int
}

// A mounted is a domain and a path that a router has, and why.
type mounted struct {
	domain, path string
	cause        cause
}

// most is how many routers a function may be given. More would take long.
const most = 100

// A program is what all packages say, by what it is said of.
type program struct {
	loose   map[string]bool
	mounts  map[string][]Mount
	causes  map[string][]cause
	readers map[string]Reader
	routes  map[string][]Route
	known   map[string][]mounted
}

func (f *Fact) program() *program {
	p := &program{loose: map[string]bool{}, mounts: map[string][]Mount{}, causes: map[string][]cause{}, readers: map[string]Reader{}, routes: map[string][]Route{}, known: map[string][]mounted{}}
	for _, own := range f.Packages {
		for _, name := range own.Loose {
			p.loose[name] = true
		}
		for i, m := range own.Given {
			p.mounts[m.To], p.causes[m.To] = append(p.mounts[m.To], m), append(p.causes[m.To], cause{own.Path, i})
		}
		for i, m := range own.Passed {
			p.mounts[m.To], p.causes[m.To] = append(p.mounts[m.To], m), append(p.causes[m.To], cause{own.Path, len(own.Given) + i})
		}
		for _, r := range own.Routes {
			p.routes[r.To] = append(p.routes[r.To], r)
		}
		for _, r := range own.Readers {
			p.readers[r.Name] = r
		}
	}

	return p
}

// above returns each domain and path that m has with what is in front of it, or nil when
// they aren't all known.
func (p *program) above(m Mount, why cause) []mounted {
	switch {
	case m.Unknown:
		return nil
	case m.From == "":
		return []mounted{{m.Domain, m.Path, why}}
	}
	var all []mounted
	for _, up := range p.given(m.From) {
		all = append(all, mounted{cmp.Or(m.Domain, up.domain), uri.Joined(up.path, m.Path), up.cause})
	}

	return all
}

// given returns each domain and path of the routers that a slot is given, or nil when they
// aren't all known.
func (p *program) given(slot string) []mounted {
	if all, ok := p.known[slot]; ok {
		return all
	}
	// A function that gives itself a router has any number of them.
	p.known[slot] = nil
	if p.loose[slot[:strings.LastIndexByte(slot, '#')]] {
		return nil
	}
	var all []mounted
	for i, m := range p.mounts[slot] {
		more := p.above(m, p.causes[slot][i])
		if len(more) == 0 || len(all) > most {
			return nil
		}
		all = append(all, more...)
	}
	p.known[slot] = all

	return all
}

// A serving is a route of a handler with its whole domain and path, and its parameters.
type serving struct {
	Route
	mounted
	params []string
}

// servings returns the routes of a handler, or nil when they aren't all known.
func (p *program) servings(handler string) (all []serving) {
	if p.loose[handler] {
		return nil
	}
	for _, r := range p.routes[handler] {
		above := p.above(r.Mount, cause{r.Package, -1})
		if len(above) == 0 {
			return nil
		}
		for _, m := range above {
			_, params, ok := uri.Paths(m.domain, m.path)
			if !ok {
				return nil
			}
			all = append(all, serving{r, m, params})
		}
	}

	return all
}

// reports are those of the package own, whose Given and Passed are at places. Another package
// that gives an application the same function has its own.
func (f *Fact) reports(own Package, places []ast.Expr) (reports Reports) {
	p := f.program()
	for _, handler := range slices.Sorted(maps.Keys(p.routes)) {
		reader, ok := p.readers[handler]
		if !ok {
			continue
		}
		routes := p.servings(handler)
		var at ast.Expr
		for _, s := range routes {
			if s.cause.path != own.Path || at != nil {
				continue
			}
			if s.Package == own.Path {
				at = s.at
			} else {
				at = places[s.cause.at]
			}
		}
		if at == nil {
			continue
		}
		said := map[string]bool{}
		for _, read := range reader.Reads {
			if said[read.Name] || slices.ContainsFunc(routes, func(s serving) bool { return slices.Contains(s.params, read.Name) }) {
				continue
			}
			said[read.Name] = true
			reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words(own.Path, reader, read, routes)})
		}
	}
	slices.SortStableFunc(reports, func(a, b analysis.Diagnostic) int { return cmp.Compare(a.Pos, b.Pos) })

	return reports
}

// slot names the parameter at i of a function.
func slot(function string, i int) string { return fmt.Sprintf("%s#%d", function, i) }

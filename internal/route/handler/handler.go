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
// sets a parameter itself. Line numbers are those of go.laravel.com v0.7.0.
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

	"go.laravel.com/str"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	whole "github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/route/reads"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/route/table"
	"github.com/mpyw/laravel-go-lint/internal/route/uri"
	"github.com/mpyw/laravel-go-lint/internal/suggest"
	"github.com/mpyw/laravel-go-lint/internal/typename"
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
	Readers []reads.Reader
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

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// A Result is what the analyzer gives of a package: its Reports, its Fact, which is empty
// where a program sets a parameter, and Given, the functions that the package itself gives an
// application's router, by their Name.
type Result struct {
	Reports Reports
	Fact    Fact
	Given   []string
}

// Analyzer records the Fact of each package, and gives its Result.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelhandlers",
	Doc:        "find the handlers of routes, and the parameters that they read",
	Requires:   []*analysis.Analyzer{inspect.Analyzer, pathvalue.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Result](),
}

// Run reports each parameter that a handler reads and none of its routes has, at the route
// of the package, or where it gives an application the function of another package that
// registers the route.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Result).Reports {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) Result {
	// Where a program sets a parameter, a handler may read one that no route has.
	if pass.ResultOf[pathvalue.Analyzer].(bool) || pass.Pkg.Path() == laravel || strings.HasPrefix(pass.Pkg.Path(), laravel+"/") {
		return Result{}
	}
	packages := map[string]Package{}
	for _, f := range whole.Facts(pass) {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	own, places := Package{Path: pass.Pkg.Path()}, []ast.Expr(nil)
	// A package that isn't read still passes on what those that it imports say. One of them
	// may use the framework in the body of a function alone.
	if pathvalue.Reaches(pass.Pkg) {
		var readers []reads.Reader
		for _, p := range packages {
			readers = append(readers, p.Readers...)
		}
		r := &reading{pass: pass, finder: reads.New(pass, readers), slots: map[*types.Var]string{}, known: map[*ast.Ident]bool{}}
		own, places = r.read()
	}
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

	result := Result{Reports: fact.reports(own, places), Fact: *fact}
	for _, m := range own.Given {
		result.Given = append(result.Given, function(m.To))
	}

	return result
}

// A reading reads one package.
type reading struct {
	pass   *analysis.Pass
	finder *reads.Finder
	// slots has the slot of each parameter of a function.
	slots map[*types.Var]string
	// known are the names of functions where their use is known.
	known map[*ast.Ident]bool
}

// read returns what the package says, and where its Given and then its Passed are.
func (r *reading) read() (p Package, places []ast.Expr) {
	p.Path = r.pass.Pkg.Path()
	in := r.pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	give := func(e ast.Expr, path string, unknown bool) {
		if name := r.name(e); name != "" {
			r.know(e)
			p.Given = append(p.Given, Mount{To: slot(name, 0), Path: path, Unknown: unknown})
			places = append(places, e)
		}
	}
	in.Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil), (*ast.CompositeLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		if pathvalue.InTest(r.pass, n) {
			return
		}
		switch n := n.(type) {
		case *ast.FuncDecl:
			r.parameters(n.Type, r.pass.TypesInfo.Defs[n.Name].(*types.Func).FullName())
		case *ast.FuncLit:
			r.parameters(n.Type, r.name(n))
		case *ast.CompositeLit:
			if typename.Is(r.pass.TypesInfo.TypeOf(n), laravel+".Routes") {
				r.routes(n, give)
			}
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(r.pass.TypesInfo, n)
			if fn == nil || len(n.Args) != 1 {
				return
			}
			switch fn.FullName() {
			case registrar + "Web", registrar + "Bare":
				give(n.Args[0], "", false)
			case registrar + "API":
				// The application sets the prefix.
				give(n.Args[0], "", true)
			}
		}
	})
	places = append(places, r.registered(&p)...)
	in.Preorder([]ast.Node{(*ast.Ident)(nil)}, func(n ast.Node) {
		id := n.(*ast.Ident)
		if fn, ok := r.pass.TypesInfo.Uses[id].(*types.Func); ok && !r.known[id] && !pathvalue.InTest(r.pass, id) && (handles(fn) || routes(fn)) {
			p.Loose = append(p.Loose, fn.Origin().FullName())
		}
	})
	slices.Sort(p.Loose)
	p.Loose = slices.Compact(p.Loose)
	p.Readers = r.finder.All()

	return p, places
}

// An application gives its router to the functions that a laravel.Routes holds, and to those
// that a package gives to the methods of its *laravel.Registrar.
const registrar = "(*go.laravel.com.Registrar)."

// routes reads a laravel.Routes. The routes of API have a prefix (router.go:29-35).
func (r *reading) routes(literal *ast.CompositeLit, give func(e ast.Expr, path string, unknown bool)) {
	fields := map[string]ast.Expr{}
	for _, e := range literal.Elts {
		if pair, ok := e.(*ast.KeyValueExpr); ok {
			fields[pair.Key.(*ast.Ident).Name] = pair.Value
		}
	}
	for _, name := range []string{"Web", "Bare"} {
		if e := fields[name]; e != nil {
			give(e, "", false)
		}
	}
	if e := fields["API"]; e != nil {
		prefix, ok := "", true
		if e := fields["APIPrefix"]; e != nil {
			prefix, ok = registration.Text(r.pass.TypesInfo, e)
		}
		ok = ok && !registration.SetsPrefix(r.pass)
		give(e, cmp.Or(prefix, "/api"), !ok)
	}
}

// registered reads the routes of the package, and the functions that it gives a router, and
// returns where it names those.
func (r *reading) registered(p *Package) (passed []ast.Expr) {
	all := table.Of(r.pass)
	mount := func(to string, at table.Place) Mount {
		m := Mount{To: to, Domain: at.Domain, Path: at.Path}
		if !at.Whole {
			m.From = r.slots[at.Router]
			m.Unknown = m.From == ""
		}

		return m
	}
	for _, m := range all.Passed {
		if !pathvalue.InTest(r.pass, m.Name) {
			r.know(m.Name)
			p.Passed = append(p.Passed, mount(slot(m.Function.FullName(), m.Index), m.Place))
			passed = append(passed, m.Name)
		}
	}
	for _, s := range all.Served {
		name := r.name(s.Handler)
		if name == "" || pathvalue.InTest(r.pass, s.Handler) {
			continue
		}
		r.know(s.Handler)
		if literal, ok := ast.Unparen(s.Handler).(*ast.FuncLit); ok {
			r.finder.Handler(literal, name)
		}
		p.Routes = append(p.Routes, Route{Mount: mount(name, s.Place), Methods: s.Methods, Package: p.Path, Place: reads.Place(r.pass, s.Handler), at: s.Handler})
	}

	return passed
}

// parameters sets the slots of a function's parameters.
func (r *reading) parameters(fn *ast.FuncType, name string) {
	i := 0
	for _, field := range fn.Params.List {
		for _, id := range field.Names {
			r.slots[r.pass.TypesInfo.Defs[id].(*types.Var)] = slot(name, i)
			i++
		}
	}
}

func (r *reading) name(e ast.Expr) string { return Name(r.pass, e) }

// Name is the name that a Fact has for the function e, also for a literal, or "" when e isn't
// a function.
func Name(pass *analysis.Pass, e ast.Expr) string {
	if literal, ok := ast.Unparen(e).(*ast.FuncLit); ok {
		return fmt.Sprintf("%s:%d", reads.Place(pass, literal), pass.Fset.Position(literal.Pos()).Column)
	}
	fn := table.Function(pass.TypesInfo, e)
	if fn == nil {
		return ""
	}

	return fn.FullName()
}

// know marks the use of the function e as known.
func (r *reading) know(e ast.Expr) {
	if id := table.Named(e); id != nil {
		r.known[id] = true
	}
}

// handles reports whether a function has the shape of a web.Handler.
func handles(fn *types.Func) bool {
	in, out := fn.Signature().Params(), fn.Signature().Results()

	return in.Len() == 1 && out.Len() == 1 && typename.Is(in.At(0).Type(), reads.Request) && typename.Is(out.At(0).Type(), "*"+laravel+"/web.Response")
}

// routes reports whether a function takes a router.
func routes(fn *types.Func) bool {
	for v := range fn.Signature().Params().Variables() {
		if typename.Is(v.Type(), "*"+laravel+"/routing.Router") {
			return true
		}
	}

	return false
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
	readers map[string]reads.Reader
	routes  map[string][]Route
	known   map[string][]mounted
}

func (f *Fact) program() *program {
	p := &program{loose: map[string]bool{}, mounts: map[string][]Mount{}, causes: map[string][]cause{}, readers: map[string]reads.Reader{}, routes: map[string][]Route{}, known: map[string][]mounted{}}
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

// Routed gives the functions that an application is certain to run for its routes, by their
// Name: roots, which its options give a router, those that they give it to, and the handlers
// of the routes that these register. A function that isn't there may have a route all the
// same, such as one that a condition registers.
func (f Fact) Routed(roots ...string) map[string]bool {
	routed, slots := map[string]bool{}, map[string]bool{}
	for _, root := range roots {
		routed[root], slots[slot(root, 0)] = true, true
	}
	for grows := true; grows; {
		grows = false
		for _, p := range f.Packages {
			for _, m := range p.Passed {
				if slots[m.From] && !slots[m.To] {
					slots[m.To], grows = true, true
					routed[function(m.To)] = true
				}
			}
		}
	}
	for _, p := range f.Packages {
		for _, r := range p.Routes {
			if slots[r.From] {
				routed[r.To] = true
			}
		}
	}

	return routed
}

// Within gives the functions that get a router from roots alone, by their Name: those of roots
// that nothing else gives one, those that they give it to, and the handlers of the routes that
// these register. A handler that a program uses in any other way isn't there.
func (f Fact) Within(roots ...string) map[string]bool {
	p := f.program()
	// inside has what is known of each slot. One that gives itself a router isn't inside.
	inside := map[string]bool{}
	var within func(slot string) bool
	within = func(slot string) bool {
		if known, ok := inside[slot]; ok || slot == "" || p.loose[function(slot)] {
			return known
		}
		inside[slot] = false
		mounts := p.mounts[slot]
		if slices.Contains(roots, function(slot)) {
			// The options that name the root give it one router.
			inside[slot] = len(mounts) == 1
		} else {
			inside[slot] = len(mounts) > 0 && !slices.ContainsFunc(mounts, func(m Mount) bool { return !within(m.From) })
		}

		return inside[slot]
	}
	all := map[string]bool{}
	for slot := range p.mounts {
		if within(slot) {
			all[function(slot)] = true
		}
	}
	for handler, routes := range p.routes {
		if !p.loose[handler] && !slices.ContainsFunc(routes, func(r Route) bool { return !within(r.From) }) {
			all[handler] = true
		}
	}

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

// function names the function of a slot.
func function(slot string) string { return slot[:strings.LastIndexByte(slot, '#')] }

// words is the report of the package at path on a read of a parameter that none of the routes
// has.
func words(path string, reader reads.Reader, read reads.Read, routes []serving) string {
	var named []string
	for _, s := range routes {
		methods := "ANY"
		if len(s.Methods) > 0 {
			methods = strings.Join(s.Methods, "|")
		}
		text := methods + " " + s.domain + s.path
		// The report is at the route when the package has it.
		if s.Package != path {
			text += " at " + s.Place
		}
		if !slices.Contains(named, text) {
			named = append(named, text)
		}
	}
	since := "its routes " + strings.Join(named, " and ") + " don't have it"
	if len(named) == 1 {
		has := "has no parameters"
		if params := routes[0].params; len(params) > 0 {
			has = "has only {" + strings.Join(params, "} and {") + "}"
		}
		since = "its route " + named[0] + " " + has
	}
	fix := ""
	if name := meant(reader, read, routes); name != "" {
		fix = fmt.Sprintf(": read %q", name)
		if strings.HasPrefix(read.Func, "FromRoute") {
			fix = fmt.Sprintf(": pass %q to %s", name, read.Func)
		}
	}

	place := " at " + read.Place
	if reader.Literal && !read.Below && routes[0].Package == path {
		// The report is at the literal that holds the read.
		place = ""
	}

	return fmt.Sprintf("%s always gets an empty %q%s, since %s%s", reader.Words, read.Name, place, since, fix)
}

// meant is the parameter that a read is certain to mean, or "". Every route has it, and the
// handler doesn't read it. It reads all the others: one that is left out, as {team} of
// /teams/{team}/orders/{id} may be, says whose order it is, and with the {id} alone the
// handler would give any team's order to everyone, where it gave none.
//
// A read in a function that the handler calls has no such parameter: another handler may
// call the function for a route that has the one that it reads.
func meant(reader reads.Reader, read reads.Read, routes []serving) string {
	if slices.ContainsFunc(reader.Reads, func(r reads.Read) bool { return r.Name == read.Name && (r.Below || r.Func != read.Func) }) {
		return ""
	}
	name := ""
	for i, s := range routes {
		left := slices.DeleteFunc(slices.Clone(s.params), func(param string) bool {
			return slices.ContainsFunc(reader.Reads, func(r reads.Read) bool { return r.Name == param })
		})
		if len(left) != 1 || i > 0 && left[0] != name || !fit(reader, read, s, left[0]) {
			return ""
		}
		name = left[0]
	}

	return name
}

// fit reports whether param, of a route's path or domain, holds what a read means. The
// handler may be on the wrong route, so the names have to say it: a read of "user" on
// /teams/{id} would find the user that has the ID of a team.
func fit(reader reads.Reader, read reads.Read, s serving, param string) bool {
	field, after := "", ""
	parts := strings.Split(s.path, "/")
	for i, part := range parts {
		name, bound, _ := strings.Cut(strings.Trim(part, "{}?."), ":")
		if strings.HasPrefix(part, "{") && name == param {
			field, after = bound, parts[i-1]
		}
	}
	finds := read.Func == "FromRoute"
	switch {
	case finds && param == read.Model:
		// FromRoute finds the model by the field of the segment, when it has one.
		return true
	case field != "":
		// The segment holds that column.
		return plain(field) == plain(read.Name)
	case plain(param) == plain(read.Name), near(read, param):
		return true
	case read.Func == "FromRouteBy", strings.HasSuffix(plain(param), "id") && finds && !read.ByID:
		// The segment may hold another column than the one that it is looked up in.
		return false
	case plain(param) == plain(read.Name)+"id", plain(param)+"id" == plain(read.Name):
		return true
	case param == "id":
		return plain(str.Singular(after)) == plain(read.Name)
	case plain(read.Name) == "id":
		return plain(str.Singular(reader.Package)) == plain(param)
	}

	return false
}

// near reports whether a read has a typo of param. The name that FromRoute gets from a model has
// none, and one edit makes another word of a short name, as of host and post.
func near(read reads.Read, param string) bool {
	const short = 6

	return !read.Inferred && len(read.Name) >= short && suggest.Nearest(read.Name, []string{param}) == param
}

// plain is a name without its case and its separators, as in postId and post_id.
func plain(name string) string {
	return strings.ToLower(strings.NewReplacer("_", "", "-", "").Replace(name))
}

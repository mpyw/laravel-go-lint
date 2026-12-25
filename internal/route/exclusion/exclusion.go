// Package exclusion reports the calls that leave out or replace a middleware
// and match none: the framework says nothing, and the middleware runs as it
// did. Line numbers are those of go.laravel.com v0.5.0.
package exclusion

import (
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
)

const laravel = "go.laravel.com"

// literalMethods are the methods that look for a middleware among others, and
// what their reports say that they do (routing/router.go:310, :411,
// web/web.go:217, :225, laravel.go:1045, :1053). Two functions are one
// middleware only when they have the same code (web/web.go:275-282).
var literalMethods = map[string]string{
	"(*" + laravel + "/routing.Router).Without": "Without excludes nothing",
	"(*" + laravel + "/routing.Route).Without":  "Without excludes nothing",
	"(*" + laravel + "/web.Stack).Remove":       "Remove removes nothing",
	"(*" + laravel + "/web.Stack).Replace":      "Replace replaces nothing",
	"(*" + laravel + ".Middleware).Remove":      "Remove removes nothing",
	"(*" + laravel + ".Middleware).Replace":     "Replace replaces nothing",
}

// Literals reports each function literal that a call looks for. No middleware
// can have been made of it, since it is written in that call.
func Literals(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		words, args := method(pass.TypesInfo, call, literalMethods)
		// A test may show that a literal matches nothing.
		if words == "" || inTest(pass, call.Pos()) {
			return
		}
		for _, arg := range args {
			if isLiteral(pass.TypesInfo, arg) {
				pass.ReportRangef(arg, "%s for this function literal, since it tells functions apart by their code: give it the function that you add as middleware", words)
			}
		}
	})
}

// isLiteral reports whether e is a middleware that is made of a function
// literal that is written in it: web.MiddlewareFunc(func...) or
// web.WrapMiddleware(func...).
func isLiteral(info *types.Info, e ast.Expr) bool {
	call, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return false
	}
	if _, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit); !ok {
		return false
	}
	if tv := info.Types[call.Fun]; tv.IsType() {
		return types.TypeString(types.Unalias(tv.Type), nil) == laravel+"/web.MiddlewareFunc"
	}
	fn := typeutil.StaticCallee(info, call)

	return fn != nil && fn.FullName() == laravel+"/web.WrapMiddleware"
}

// globals are the middleware that every application runs on each request
// before it chooses a route (laravel.go:1064-1072, :643-655). A route's
// Without takes middleware out of the stack of the route only
// (routing/router.go:449-457).
var globals = []string{"SecurityHeaders", "TrustHosts", "HandleCORS", "SpoofMethods", "TrimStrings", "ConvertEmptyStrings"}

// A Fact holds what a package and all those it imports say of the global
// middleware. A driver gives a package only the facts of its direct imports,
// so each fact has the rest too.
type Fact struct {
	Packages []Package
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string {
	uses, excluded := 0, 0
	for _, p := range f.Packages {
		uses += len(p.Uses)
		excluded += len(p.Excluded)
	}

	return fmt.Sprintf("%d uses of global middleware, %d exclusions", uses, excluded)
}

// A Package is what one package says of the global middleware.
type Package struct {
	Path string
	// Uses are the global middleware that it names other than to leave it out
	// of a route.
	Uses []string
	// Moved is whether it reads the global stack, whose middleware it may then
	// add to another.
	Moved    bool
	Excluded []Exclusion
	// Reported are the exclusions, of any package, that it has a report on.
	Reported []Exclusion
}

// An Exclusion is a route's Without of a global middleware.
type Exclusion struct {
	Name string
	// Package, File, and Line are its place, on any machine.
	Package, File string
	Line, Column  int
}

func (e Exclusion) String() string { return fmt.Sprintf("%s/%s:%d", e.Package, e.File, e.Line) }

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelexclusions",
	Doc:        "find the global middleware that routes leave out, and those that packages use elsewhere",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Global reports each route that leaves out a global middleware that the
// application doesn't add anywhere. It is reported in the package that builds
// the application's options, since that one sees the routes and the options.
func Global(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

// check reads a package, and exports the Fact of it and its imports.
func check(pass *analysis.Pass) Reports {
	packages := map[string]Package{}
	for _, f := range pass.AllPackageFacts() {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	// The framework's packages add the global middleware themselves.
	if ofFramework(pass.Pkg) {
		return nil
	}
	own, places, options := read(pass)
	packages[own.Path] = own

	var reports Reports
	if options != nil {
		reports, own.Reported = report(packages, places, options)
		packages[own.Path] = own
	}

	fact := &Fact{}
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		if p := packages[path]; len(p.Uses)+len(p.Excluded) > 0 || p.Moved {
			fact.Packages = append(fact.Packages, p)
		}
	}
	if len(fact.Packages) > 0 {
		pass.ExportPackageFact(fact)
	}

	return reports
}

// report returns the reports on the exclusions of packages, and those
// exclusions. places are the calls of the package that builds the options,
// and options is where it builds them.
func report(packages map[string]Package, places map[Exclusion]ast.Expr, options ast.Node) (reports Reports, reported []Exclusion) {
	used := map[string]bool{}
	done := map[Exclusion]bool{}
	var excluded []Exclusion
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		p := packages[path]
		if p.Moved {
			return nil, nil
		}
		for _, name := range p.Uses {
			used[name] = true
		}
		for _, e := range p.Reported {
			done[e] = true
		}
		excluded = append(excluded, p.Excluded...)
	}
	for _, e := range excluded {
		if used[e.Name] || done[e] {
			continue
		}
		reported = append(reported, e)
		d := analysis.Diagnostic{Message: fmt.Sprintf("Without excludes no middleware.%s, since Laravel runs it on every request before it chooses a route: remove it from Without", e.Name)}
		if at, ok := places[e]; ok {
			d.Pos, d.End = at.Pos(), at.End()
		} else {
			d.Pos, d.End = options.Pos(), options.End()
			d.Message = fmt.Sprintf("Without, in the call at %s, excludes no middleware.%s, since Laravel runs it on every request before it chooses a route: remove it from that call", e, e.Name)
		}
		reports = append(reports, d)
	}

	return reports, reported
}

// read reads what a package says of the global middleware, the places of its
// exclusions, and where it builds the options of an application.
func read(pass *analysis.Pass) (p Package, places map[Exclusion]ast.Expr, options ast.Node) {
	p.Path = pass.Pkg.Path()
	places = map[Exclusion]ast.Expr{}
	info := pass.TypesInfo
	// excluding are the names of types in arguments of Without.
	excluding := map[*ast.Ident]bool{}
	// called are the selectors whose method is called.
	called := map[ast.Expr]bool{}
	var stacks []*ast.SelectorExpr
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil), (*ast.SelectorExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.CallExpr:
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
				called[ast.Unparen(sel.X)] = true
			}
			_, args := method(info, n, routeWithout)
			for _, arg := range args {
				name, id := global(info, arg)
				if name == "" {
					continue
				}
				excluding[id] = true
				if !inTest(pass, n.Pos()) {
					at := pass.Fset.Position(arg.Pos())
					e := Exclusion{name, p.Path, filepath.Base(at.Filename), at.Line, at.Column}
					p.Excluded = append(p.Excluded, e)
					places[e] = arg
				}
			}
		case *ast.CompositeLit:
			if options == nil && !inTest(pass, n.Pos()) && types.TypeString(types.Unalias(info.TypeOf(n)), nil) == laravel+".Options" {
				options = n
			}
		case *ast.SelectorExpr:
			if v, ok := info.Uses[n.Sel].(*types.Var); ok && v.IsField() && v.Name() == "Global" && v.Pkg() != nil && v.Pkg().Path() == laravel {
				stacks = append(stacks, n)
			}
		}
	})
	for _, s := range stacks {
		p.Moved = p.Moved || !called[s]
	}
	for id, object := range info.Uses {
		if name := globalName(object); name != "" && !excluding[id] && !slices.Contains(p.Uses, name) {
			p.Uses = append(p.Uses, name)
		}
	}
	slices.Sort(p.Uses)

	return p, places, options
}

var routeWithout = map[string]string{
	"(*" + laravel + "/routing.Router).Without": "Without",
	"(*" + laravel + "/routing.Route).Without":  "Without",
}

// global returns the global middleware that e is a literal of, such as
// middleware.TrimStrings{}, and the name of its type in e, or "".
func global(info *types.Info, e ast.Expr) (name string, id *ast.Ident) {
	e = ast.Unparen(e)
	if address, ok := e.(*ast.UnaryExpr); ok && address.Op == token.AND {
		e = ast.Unparen(address.X)
	}
	literal, ok := e.(*ast.CompositeLit)
	if !ok {
		return "", nil
	}
	switch t := ast.Unparen(literal.Type).(type) {
	case *ast.Ident:
		id = t
	case *ast.SelectorExpr:
		id = t.Sel
	default:
		return "", nil
	}

	return globalName(info.Uses[id]), id
}

// globalName returns the name of object when it is the type of a global
// middleware, or "". An alias of one names it too.
func globalName(object types.Object) string {
	tn, ok := object.(*types.TypeName)
	if !ok {
		return ""
	}
	named, ok := types.Unalias(tn.Type()).(*types.Named)
	if !ok || named.Obj().Pkg() == nil || named.Obj().Pkg().Path() != laravel+"/middleware" || !slices.Contains(globals, named.Obj().Name()) {
		return ""
	}

	return named.Obj().Name()
}

func inTest(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.Position(pos).Filename, "_test.go")
}

// method returns what methods says of the method that call calls on a value,
// and the call's arguments, or "" for another call.
func method(info *types.Info, call *ast.CallExpr, methods map[string]string) (words string, args []ast.Expr) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || info.Selections[sel] == nil || info.Selections[sel].Kind() != types.MethodVal || call.Ellipsis.IsValid() {
		return "", nil
	}
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return "", nil
	}

	if words = methods[fn.FullName()]; words == "" {
		return "", nil
	}

	return words, call.Args
}

// ofFramework reports whether pkg is one of the framework's.
func ofFramework(pkg *types.Package) bool {
	return pkg.Path() == laravel || strings.HasPrefix(pkg.Path(), laravel+"/")
}

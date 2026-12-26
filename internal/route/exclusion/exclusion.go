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

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const laravel = "go.laravel.com"

// The reports on a function literal. Replace gives the stack the function that
// it looks for, so naming another function there would change nothing. The old
// one has to go, and the new one gets a place of its own.
const (
	withoutLiteral = "Without excludes nothing here, since no middleware is this function literal: give it the function that you added as middleware"
	removeLiteral  = "Remove removes nothing here, since no middleware is this function literal: give it the function that you added as middleware"
	replaceLiteral = "Replace replaces nothing here, since no middleware is this function literal: take the old one out with Remove, and add this one where its order is right"
)

// literalMethods are the methods that look for a middleware among others, and
// their reports (routing/router.go:310, :411, web/web.go:217, :225,
// laravel.go:1045, :1053). Two functions are one middleware only when they have
// the same code (web/web.go:275-282).
var literalMethods = map[string]string{
	"(*" + laravel + "/routing.Router).Without": withoutLiteral,
	"(*" + laravel + "/routing.Route).Without":  withoutLiteral,
	"(*" + laravel + "/web.Stack).Remove":       removeLiteral,
	"(*" + laravel + "/web.Stack).Replace":      replaceLiteral,
	"(*" + laravel + ".Middleware).Remove":      removeLiteral,
	"(*" + laravel + ".Middleware).Replace":     replaceLiteral,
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
				pass.ReportRangef(arg, "%s", words)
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
		return typename.Is(tv.Type, laravel+"/web.MiddlewareFunc")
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
	// Unsure is whether it reads the global stack, whose middleware it may then
	// add to another, or lets the application run a function on its stacks that
	// isn't written there, such as one in a variable.
	Unsure bool
	// Application is whether it builds the options of one.
	Application bool
	Excluded    []Exclusion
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
// application doesn't add anywhere. The report is in the program, package main,
// which has all the others below it. The package with the laravel.Options isn't
// enough: main may still change them, or give them the function that moves a
// middleware to the web group.
func Global(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

// check reads a package, and exports the Fact of it and its imports.
func check(pass *analysis.Pass) Reports {
	packages := map[string]Package{}
	for _, f := range program.Facts(pass) {
		for _, p := range f.Fact.(*Fact).Packages {
			packages[p.Path] = p
		}
	}
	// The framework's own code adds the global middleware, and reads its options.
	if path := pass.Pkg.Path(); path == laravel || path == laravel+"/middleware" {
		return nil
	}
	var places map[Exclusion]ast.Expr
	// A package that never meets the framework only passes on what its imports say.
	if pathvalue.Reaches(pass.Pkg) {
		var own Package
		own, places = read(pass)
		packages[own.Path] = own
	}

	fact := &Fact{}
	for _, path := range slices.Sorted(maps.Keys(packages)) {
		if p := packages[path]; len(p.Uses)+len(p.Excluded) > 0 || p.Unsure || p.Application {
			fact.Packages = append(fact.Packages, p)
		}
	}
	if len(fact.Packages) > 0 {
		pass.ExportPackageFact(fact)
	}

	return report(pass, fact.Packages, places)
}

// report returns the reports on a program, whose packages are those given, and
// none for another package. places are the calls that it has itself.
func report(pass *analysis.Pass, packages []Package, places map[Exclusion]ast.Expr) (reports Reports) {
	program := programOf(pass.Pkg)
	if program == nil {
		return nil
	}
	used := map[string]bool{}
	application := false
	var excluded []Exclusion
	for _, p := range packages {
		if p.Unsure {
			return nil
		}
		for _, name := range p.Uses {
			used[name] = true
		}
		application = application || p.Application
		excluded = append(excluded, p.Excluded...)
	}
	if !application {
		return nil
	}
	for _, e := range excluded {
		if used[e.Name] {
			continue
		}
		if at, ok := places[e]; ok {
			reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf("Without excludes no middleware.%s, since Laravel runs it on every request before it chooses a route: remove it from Without", e.Name)})
			continue
		}
		// Another module's docs may ask the application to move the middleware.
		if !hint.Ours(pass, types.NewPackage(e.Package, "")) {
			continue
		}
		// Another application may share the route, and need the call. So the
		// report gives no fix.
		reports = append(reports, analysis.Diagnostic{
			Pos:     program.Pos(),
			End:     program.Pos() + token.Pos(len(program.Name())),
			Message: fmt.Sprintf("Without, in the call at %s, excludes no middleware.%s in this application, since Laravel runs it on every request before it chooses a route", e, e.Name),
		})
	}

	return reports
}

// programOf gives the main function of a program, or nil for any other package.
// The one that go test writes, whose path ends in .test, is no program of the
// user's.
func programOf(pkg *types.Package) types.Object {
	if pkg.Name() != "main" || strings.HasSuffix(pkg.Path(), ".test") {
		return nil
	}

	return pkg.Scope().Lookup("main")
}

// read reads what a package says of the global middleware, and the places of
// its exclusions.
func read(pass *analysis.Pass) (p Package, places map[Exclusion]ast.Expr) {
	p.Path = pass.Pkg.Path()
	places = map[Exclusion]ast.Expr{}
	info := pass.TypesInfo
	// said are the names that say nothing more: those of types in arguments of
	// Without, of aliases, of stacks whose method is called, and of what is given a function
	// that is written there.
	said := map[*ast.Ident]bool{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil), (*ast.TypeSpec)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.TypeSpec:
			// Each use of an alias says what the middleware is for.
			if n.Assign.IsValid() {
				if id := nameOf(n.Type); id != nil {
					said[id] = true
				}
			}
		case *ast.CallExpr:
			if sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok {
				if stack, ok := ast.Unparen(sel.X).(*ast.SelectorExpr); ok && changesStacks(info.Uses[stack.Sel]) {
					said[stack.Sel] = true
				}
				said[sel.Sel] = len(n.Args) == 1 && isWritten(info, n.Args[0])
			}
			_, args := method(info, n, routeWithout)
			for _, arg := range args {
				name, id := global(info, arg)
				if name == "" {
					continue
				}
				said[id] = true
				if !inTest(pass, n.Pos()) {
					at := pass.Fset.Position(arg.Pos())
					e := Exclusion{name, p.Path, filepath.Base(at.Filename), at.Line, at.Column}
					p.Excluded = append(p.Excluded, e)
					places[e] = arg
				}
			}
		case *ast.CompositeLit:
			options := typename.Is(info.TypeOf(n), laravel+".Options")
			for _, element := range n.Elts {
				pair, ok := element.(*ast.KeyValueExpr)
				if !ok {
					continue
				}
				if key, ok := pair.Key.(*ast.Ident); ok {
					said[key] = isWritten(info, pair.Value)
				}
				p.Application = p.Application || options && !inTest(pass, n.Pos())
			}
		}
	})
	for id, object := range info.Uses {
		if said[id] {
			continue
		}
		p.Unsure = p.Unsure || changesStacks(object)
		if name := globalName(object); name != "" && !slices.Contains(p.Uses, name) {
			p.Uses = append(p.Uses, name)
		}
	}
	slices.Sort(p.Uses)

	return p, places
}

// changesStacks reports whether object is the global stack of a
// laravel.Middleware, or what takes a function that changes one: the field
// Middleware of laravel.Options or the method of laravel.Registrar.
func changesStacks(object types.Object) bool {
	if object == nil || object.Pkg() == nil || object.Pkg().Path() != laravel {
		return false
	}
	switch object := object.(type) {
	case *types.Var:
		return object.IsField() && (object.Name() == "Global" || object.Name() == "Middleware")
	case *types.Func:
		return object.FullName() == "(*"+laravel+".Registrar).Middleware"
	}

	return false
}

// isWritten reports whether e is a function that is known where it is given: a
// literal, a declared function, or nil.
func isWritten(info *types.Info, e ast.Expr) bool {
	var id *ast.Ident
	switch e := ast.Unparen(e).(type) {
	case *ast.FuncLit:
		return true
	case *ast.Ident:
		id = e
	case *ast.SelectorExpr:
		id = e.Sel
	default:
		return false
	}
	switch object := info.Uses[id].(type) {
	case *types.Nil:
		return true
	case *types.Func:
		recv := object.Signature().Recv()

		return recv == nil || !types.IsInterface(recv.Type())
	}

	return false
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
	if id = nameOf(literal.Type); id == nil {
		return "", nil
	}

	return globalName(info.Uses[id]), id
}

// nameOf returns the name that e, a type, is, without that of its package, or nil.
func nameOf(e ast.Expr) *ast.Ident {
	switch e := ast.Unparen(e).(type) {
	case *ast.Ident:
		return e
	case *ast.SelectorExpr:
		return e.Sel
	}

	return nil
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

	if words = methods[typename.Function(fn)]; words == "" {
		return "", nil
	}

	return words, call.Args
}

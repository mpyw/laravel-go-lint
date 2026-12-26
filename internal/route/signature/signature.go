// Package signature reports a signed link to a named route in a program that
// never verifies a signature. urls.SignedRoute only adds the signature to the
// URL (urls/signed.go:111-121). middleware.ValidateSignature
// (middleware/signature.go:23-26) or (*web.Request).HasValidSignature
// (web/request.go:727-729) has to check it, and without one, anyone changes the
// link. Line numbers are those of go.laravel.com v0.5.0.
//
// The call, the route, and the check may be in three packages, so what each
// package says is a fact, and the report is in package main, which has them all.
// Which route checks which link isn't read: any mention of a check, anywhere in
// the program, is taken for one of every link. A route that a login or a
// middleware of the application may guard has no report, since a visitor who
// changes its link may get nothing.
package signature

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/route/guard"
	"github.com/mpyw/laravel-go-lint/internal/route/registration"
	"github.com/mpyw/laravel-go-lint/internal/typename"
)

const laravel = "go.laravel.com"

// signing are the functions that sign a link to a named route, with the place of
// the name in their arguments.
var signing = map[string]int{
	laravel + "/urls.SignedRoute":                                 1,
	laravel + "/urls.TemporarySignedRoute":                        1,
	laravel + "/urls.TemporarySignedRouteUntil":                   1,
	"(*" + laravel + "/urls.Generator).SignedRoute":               0,
	"(*" + laravel + "/urls.Generator).TemporarySignedRoute":      0,
	"(*" + laravel + "/urls.Generator).TemporarySignedRouteUntil": 0,
}

// checking are the framework's functions and types that verify a signature, or
// that make a handler that does. TestCheckingIsTheFrameworks compares them with
// its source.
var checking = map[string]bool{
	laravel + "/middleware.ValidateSignature":          true,
	laravel + "/urls.Verify":                           true,
	"(*" + laravel + "/urls.Generator).Verify":         true,
	"(*" + laravel + "/web.Request).HasValidSignature": true,
	laravel + "/auth.VerifyEmail":                      true,
	laravel + "/workflow.Accept":                       true,
	laravel + "/workflow.Routes":                       true,
}

// A Call signs a link to the route Name, outside a test.
type Call struct {
	Name string
	// Package, File, and Line are its place, on any machine.
	Package, File string
	Line          int
}

// A Route is a named route: its constant name, without the names of its groups,
// the function that registers it, "" for a literal of the package, and whether
// something that the function shows may guard it.
type Route struct {
	Name, Function string
	Guarded        bool
}

// A Fact holds what a package and all those it imports say of signed links. A
// driver gives a package only the facts of its direct imports, so each fact has
// the rest too.
type Fact struct {
	// Checked is whether any of them verifies a signature.
	Checked bool
	// Reading are the modules with a constant text or a tag that has the word
	// signature in it, by which a program may check one by hand. Those of other
	// modules than the program's, as crypto/x509 has them, are of something else.
	Reading []string
	Routes  []Route
	Given   []guard.Given
	Calls   []Call
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

func (f *Fact) String() string {
	return fmt.Sprintf("%t, %d route names, %d signed links", f.Checked, len(f.Routes), len(f.Calls))
}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Messages are the reports' words, for tests of whole programs.
func (r Reports) Messages() []string {
	var messages []string
	for _, d := range r {
		messages = append(messages, d.Message)
	}

	return messages
}

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelsignatures",
	Doc:        "find the signed links to named routes, and whether a program verifies a signature",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each signed link of a program that verifies no signature, at the
// call in package main, or at the main function for one of a package that it
// imports.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

const (
	never = "never checked, since nothing in the program verifies a signature: add middleware.ValidateSignature{} to the route %q, or call Request.HasValidSignature in its handler"
)

func check(pass *analysis.Pass) Reports {
	// The framework's own links are verified by its own handlers.
	if path := pass.Pkg.Path(); path == laravel || strings.HasPrefix(path, laravel+"/") {
		return nil
	}
	fact := &Fact{}
	for _, f := range program.Facts(pass) {
		imported := f.Fact.(*Fact)
		fact.Checked = fact.Checked || imported.Checked
		fact.Reading = append(fact.Reading, imported.Reading...)
		fact.Routes = append(fact.Routes, imported.Routes...)
		fact.Given = append(fact.Given, imported.Given...)
		fact.Calls = append(fact.Calls, imported.Calls...)
	}
	own := read(pass, fact)
	fact.Reading = unique(fact.Reading)
	fact.Routes = unique(fact.Routes)
	fact.Given = unique(fact.Given)
	slices.SortFunc(fact.Calls, func(a, b Call) int {
		return cmp.Or(cmp.Compare(a.Package, b.Package), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Name, b.Name))
	})
	fact.Calls = slices.Compact(fact.Calls)
	if fact.Checked || len(fact.Reading)+len(fact.Routes)+len(fact.Given)+len(fact.Calls) > 0 {
		pass.ExportPackageFact(fact)
	}

	// The main package that go test makes of a test doesn't have the whole
	// program.
	if fact.Checked || slices.Contains(fact.Reading, module(pass)) || pass.Pkg.Name() != "main" || strings.HasSuffix(pass.Pkg.Path(), ".test") {
		return nil
	}
	var entry *ast.Ident
	for _, file := range pass.Files {
		for _, decl := range file.Decls {
			if fn, ok := decl.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "main" {
				entry = fn.Name
			}
		}
	}
	var reports Reports
	for _, c := range fact.Calls {
		// A route of another program may check it.
		if !fact.open(c.Name) {
			continue
		}
		if at := own[c]; at != nil {
			reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf("this signed link is "+never, c.Name)})
		} else if entry != nil && c.Package != pass.Pkg.Path() {
			reports = append(reports, analysis.Diagnostic{Pos: entry.Pos(), End: entry.End(), Message: fmt.Sprintf("the signed link that %s/%s:%d builds is "+never, c.Package, c.File, c.Line, c.Name)})
		}
	}

	return reports
}

// unique sorts a list and leaves out what it has twice.
func unique[T comparable](list []T) []T {
	slices.SortFunc(list, func(a, b T) int { return cmp.Compare(fmt.Sprint(a), fmt.Sprint(b)) })

	return slices.Compact(list)
}

// open reports whether the program has a route of the name, and nothing guards
// any route that may have it.
func (f *Fact) open(name string) bool {
	found := false
	for _, r := range f.Routes {
		if strings.HasSuffix(name, r.Name) {
			if r.Guarded || f.guarded(r.Function, map[string]bool{}) {
				return false
			}
			found = true
		}
	}

	return found
}

// guarded reports whether a function is given a router whose routes something
// may guard, by any of the functions that call it.
func (f *Fact) guarded(function string, seen map[string]bool) bool {
	if seen[function] {
		return false
	}
	seen[function] = true

	return slices.ContainsFunc(f.Given, func(g guard.Given) bool {
		return strings.HasSuffix(function, g.To) && (g.Guarded || f.guarded(g.From, seen))
	})
}

// read adds what the package says to fact, and returns where its own calls are.
func read(pass *analysis.Pass, fact *Fact) map[Call]*ast.CallExpr {
	own := map[Call]*ast.CallExpr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	g := guard.New(pass.TypesInfo, in)
	in.WithStack([]ast.Node{(*ast.Ident)(nil), (*ast.BasicLit)(nil), (*ast.Field)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		switch n := n.(type) {
		case *ast.Field:
			// Such as a field that input binds the parameter to.
			if n.Tag != nil {
				fact.reads(pass, n.Tag.Value)
			}
		case *ast.Ident:
			fact.Checked = fact.Checked || checks(pass.TypesInfo.Uses[n])
			fact.reads(pass, text(pass.TypesInfo, n))
		case *ast.BasicLit:
			fact.reads(pass, text(pass.TypesInfo, n))
		case *ast.CallExpr:
			if inTest(pass, n.Pos()) {
				return true
			}
			if given, ok := g.Given(n, stack); ok {
				fact.Given = append(fact.Given, given)
			}
			if method, _ := registration.RouteMethod(pass.TypesInfo, n); method == "Name" {
				if name, ok := registration.Text(pass.TypesInfo, n.Args[0]); ok && name != "" {
					fact.Routes = append(fact.Routes, Route{name, g.Function(stack), g.Around(stack, true)})
				}
			}
			fn, _ := typeutil.Callee(pass.TypesInfo, n).(*types.Func)
			if fn == nil {
				return true
			}
			// The arguments may be one call of several results.
			at, ok := signing[fn.FullName()]
			if !ok || len(n.Args) <= at {
				return true
			}
			if name, ok := registration.Text(pass.TypesInfo, n.Args[at]); ok {
				place := pass.Fset.Position(n.Pos())
				c := Call{name, pass.Pkg.Path(), filepath.Base(place.Filename), place.Line}
				own[c] = n
				fact.Calls = append(fact.Calls, c)
			}
		}

		return true
	})

	return own
}

// text is the constant text e, or "".
func text(info *types.Info, e ast.Expr) string {
	value := info.Types[e].Value
	if value == nil || value.Kind() != constant.String {
		return ""
	}

	return constant.StringVal(value)
}

// reads notes a text that is the name of the signature's query parameter, or has
// it.
func (f *Fact) reads(pass *analysis.Pass, text string) {
	f.Checked = f.Checked || text == "signature"
	if path := module(pass); path != "" && strings.Contains(text, "signature") {
		f.Reading = append(f.Reading, path)
	}
}

// module is the path of the module that a package is of, or "" when the driver
// doesn't tell.
func module(pass *analysis.Pass) (path string) {
	if pass.Module != nil {
		path = pass.Module.Path
	}

	return path
}

// checks reports whether using an object may verify a signature: one of the
// framework's, or a method of an interface by the name and the shape of one.
func checks(obj types.Object) bool {
	switch obj := obj.(type) {
	case *types.TypeName:
		return obj.Pkg() != nil && checking[obj.Pkg().Path()+"."+obj.Name()]
	case *types.Func:
		if checking[obj.Origin().FullName()] {
			return true
		}
		signature := obj.Signature()
		if signature.Recv() == nil || !types.IsInterface(signature.Recv().Type()) {
			return false
		}

		return obj.Name() == "HasValidSignature" || obj.Name() == "Verify" && signature.Params().Len() > 0 && typename.Is(signature.Params().At(0).Type(), "*net/url.URL")
	}

	return false
}

func inTest(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.Position(pos).Filename, "_test.go")
}

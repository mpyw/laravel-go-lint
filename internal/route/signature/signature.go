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
// the program, is taken for one of every link.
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

	"github.com/mpyw/laravel-go-lint/internal/route/registration"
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

// A Fact holds what a package and all those it imports say of signed links. A
// driver gives a package only the facts of its direct imports, so each fact has
// the rest too.
type Fact struct {
	// Checked is whether any of them verifies a signature.
	Checked bool
	// Routes are the constant names that they give routes.
	Routes []string
	Calls  []Call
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
	for _, f := range pass.AllPackageFacts() {
		imported := f.Fact.(*Fact)
		fact.Checked = fact.Checked || imported.Checked
		fact.Routes = append(fact.Routes, imported.Routes...)
		fact.Calls = append(fact.Calls, imported.Calls...)
	}
	own := read(pass, fact)
	slices.Sort(fact.Routes)
	fact.Routes = slices.Compact(fact.Routes)
	slices.SortFunc(fact.Calls, func(a, b Call) int {
		return cmp.Or(cmp.Compare(a.Package, b.Package), cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line), cmp.Compare(a.Name, b.Name))
	})
	fact.Calls = slices.Compact(fact.Calls)
	if fact.Checked || len(fact.Routes)+len(fact.Calls) > 0 {
		pass.ExportPackageFact(fact)
	}

	// The main package that go test makes of a test doesn't have the whole
	// program.
	if fact.Checked || pass.Pkg.Name() != "main" || strings.HasSuffix(pass.Pkg.Path(), ".test") {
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
		if !slices.ContainsFunc(fact.Routes, func(name string) bool { return strings.HasSuffix(c.Name, name) }) {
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

// read adds what the package says to fact, and returns where its own calls are.
func read(pass *analysis.Pass, fact *Fact) map[Call]*ast.CallExpr {
	own := map[Call]*ast.CallExpr{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.Ident)(nil), (*ast.BasicLit)(nil), (*ast.CallExpr)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.Ident:
			fact.Checked = fact.Checked || checks(pass.TypesInfo.Uses[n]) || isParameter(pass.TypesInfo, n)
		case *ast.BasicLit:
			fact.Checked = fact.Checked || isParameter(pass.TypesInfo, n)
		case *ast.CallExpr:
			if inTest(pass, n.Pos()) {
				return
			}
			if method, _ := registration.RouteMethod(pass.TypesInfo, n); method == "Name" {
				if name, ok := registration.Text(pass.TypesInfo, n.Args[0]); ok && name != "" {
					fact.Routes = append(fact.Routes, name)
				}
			}
			fn, _ := typeutil.Callee(pass.TypesInfo, n).(*types.Func)
			if fn == nil {
				return
			}
			// The arguments may be one call of several results.
			at, ok := signing[fn.FullName()]
			if !ok || len(n.Args) <= at {
				return
			}
			if name, ok := registration.Text(pass.TypesInfo, n.Args[at]); ok {
				place := pass.Fset.Position(n.Pos())
				c := Call{name, pass.Pkg.Path(), filepath.Base(place.Filename), place.Line}
				own[c] = n
				fact.Calls = append(fact.Calls, c)
			}
		}
	})

	return own
}

// isParameter reports whether e is the name of the signature's query parameter,
// by which a program may read it by itself.
func isParameter(info *types.Info, e ast.Expr) bool {
	value := info.Types[e].Value

	return value != nil && value.Kind() == constant.String && constant.StringVal(value) == "signature"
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

		return obj.Name() == "HasValidSignature" || obj.Name() == "Verify" && signature.Params().Len() > 0 && signature.Params().At(0).Type().String() == "*net/url.URL"
	}

	return false
}

func inTest(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.Position(pos).Filename, "_test.go")
}

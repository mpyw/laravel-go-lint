// Package pathvalue reads the calls of go.laravel.com that take a parameter of a route
// from a request, and finds the programs that set one themselves. Line numbers are those
// of go.laravel.com v0.5.0.
package pathvalue

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"go.laravel.com/str"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/model/schema"
	"github.com/mpyw/laravel-go-lint/internal/validation/entry"
)

const laravel = "go.laravel.com"

// Sets is the fact of a package that sets a parameter of a request, as a middleware may,
// or that imports such a package.
type Sets struct{}

// AFact marks Sets as an analysis fact.
func (*Sets) AFact() {}

// Analyzer tells whether a package, or one that it imports, sets a parameter of a request.
// Its handlers and callbacks may then read a parameter that no route or pattern has.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelpathvalues",
	Doc:        "find the packages that set a parameter of a request, which no route has",
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Sets)},
	ResultType: reflect.TypeFor[bool](),
}

func check(pass *analysis.Pass) bool {
	if !sets(pass) {
		return false
	}
	pass.ExportPackageFact(new(Sets))

	return true
}

// sets reports whether a package, or one that it imports, sets a parameter of a request
// outside its tests. The framework does so only for the patterns of its routes and
// channels.
func sets(pass *analysis.Pass) bool {
	if ofFramework(pass.Pkg) {
		return false
	}
	packages := Imported(pass)
	if slices.ContainsFunc(packages, func(p *types.Package) bool { return pass.ImportPackageFact(p, new(Sets)) }) {
		return true
	}
	// Reading each package that a program is built from would take long.
	if !Imports(packages, "net/http", laravel+"/web") {
		return false
	}
	for id, obj := range pass.TypesInfo.Uses {
		if fn, ok := obj.(*types.Func); ok && fn.FullName() == "(*net/http.Request).SetPathValue" && !InTest(pass, id) {
			return true
		}
	}

	return false
}

// Imported returns the packages that a package imports outside its tests.
func Imported(pass *analysis.Pass) (packages []*types.Package) {
	for _, file := range pass.Files {
		if InTest(pass, file) {
			continue
		}
		for _, spec := range file.Imports {
			packages = append(packages, pass.TypesInfo.PkgNameOf(spec).Imported())
		}
	}

	return packages
}

// Imports reports whether packages has one of paths.
func Imports(packages []*types.Package, paths ...string) bool {
	return slices.ContainsFunc(packages, func(p *types.Package) bool { return slices.Contains(paths, p.Path()) })
}

// Reaches reports whether pkg imports a package of the framework, itself or through the
// packages that it imports. One that doesn't can't have a router or a request, not even
// under another name, as with type Request = web.Request in a package between them. Most of
// the packages that a program is built from don't, such as those of the standard library,
// and reading each would take long.
//
// It is false too when only the bodies of the functions that pkg calls use the framework, and
// go vet reads their packages from export data, whose Imports are those that its API needs.
// Such a package has no router and no request either, but the facts that it is given may tell
// of some, and it has to pass those on.
func Reaches(pkg *types.Package) bool {
	seen := map[*types.Package]bool{}
	var reaches func(p *types.Package) bool
	reaches = func(p *types.Package) bool {
		if seen[p] {
			return false
		}
		seen[p] = true

		return ofFramework(p) || slices.ContainsFunc(p.Imports(), reaches)
	}

	return reaches(pkg)
}

func ofFramework(p *types.Package) bool {
	return p.Path() == laravel || strings.HasPrefix(p.Path(), laravel+"/")
}

// InTest reports whether n is in a file of tests.
func InTest(pass *analysis.Pass, n ast.Node) bool {
	return strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go")
}

// readers are the functions that read a parameter of a request, with the place of its
// name among the arguments. The request is the receiver when that is 0, and the first
// argument otherwise. TestReadersAreTheFrameworks reads the framework's source for them.
var readers = map[string]int{
	"(*net/http.Request).PathValue":                  0,
	"(*go.laravel.com/web.Request).PathInt":          0,
	"go.laravel.com/model.FromRoute":                 1,
	"go.laravel.com/model.FromRouteBy":               1,
	"(*go.laravel.com/model.Builder[T]).FromRoute":   1,
	"(*go.laravel.com/model.Builder[T]).FromRouteBy": 1,
}

// A Read is a call that reads the parameter Name of the request From. Func is the name of
// the function that it calls. Inferred is whether FromRoute gets the parameter's name from
// its model.
type Read struct {
	From     ast.Expr
	Func     string
	Name     string
	Inferred bool
}

// Of returns what call reads, and false for a call that reads no parameter, or one whose
// name isn't certain.
func Of(info *types.Info, call *ast.CallExpr) (Read, bool) {
	fn := typeutil.StaticCallee(info, call)
	if fn == nil {
		return Read{}, false
	}
	at, ok := readers[fn.Origin().FullName()]
	args := entry.Args(info, call)
	// One call may give all the arguments of a method expression, and then there are none.
	if !ok || len(args) == 0 {
		return Read{}, false
	}
	r := Read{Func: fn.Name()}
	if at == 0 {
		r.From = Receiver(call)
	} else {
		r.From = args[0]
	}
	switch {
	case len(args) == at:
		r.Name, r.Inferred = ParameterOf(Model(info, call)), true
	case r.Func == "FromRoute" && len(args) > at+1:
		// It panics for two names.
	default:
		if value := info.Types[args[at]].Value; value != nil {
			r.Name = constant.StringVal(value)
		}
	}

	return r, r.Name != ""
}

// Model is the type of the model that a call of FromRoute or FromRouteBy finds, which is
// its first result.
func Model(info *types.Info, call *ast.CallExpr) types.Type {
	return info.TypeOf(call).(*types.Tuple).At(0).Type()
}

// Receiver returns what a method is called on, or its type for a method expression's
// call.
func Receiver(call *ast.CallExpr) ast.Expr {
	fun := ast.Unparen(call.Fun)
	if index, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(index.X)
	}

	return fun.(*ast.SelectorExpr).X
}

// ParameterOf returns the name of the parameter that FromRoute reads for a model that
// isn't told one (model/route.go:95), or "" when the framework may not get that far. What
// the model's TableName and RouteKeyName return makes no difference to the name.
func ParameterOf(t types.Type) string {
	// Read gives nil for a type parameter, and for a type with type arguments.
	m := schema.NewReader(func(*types.Func) (string, bool) { return "id", true }).Read(t)
	if m == nil || !m.Usable() {
		return ""
	}

	return str.Snake(m.Name)
}

// Package unregistered reports the logins of go.laravel.com/auth/social with a provider
// that nothing in the program registers. social.Redirect answers 404 then, and social.User
// gives that error (auth/social/social.go:221-224, :294-297). Line numbers are those of
// go.laravel.com v0.5.0.
//
// A provider is one of Laravel's, or one that Options.SocialProviders or a package's
// (*laravel.Registrar).SocialProvider adds (auth/social/drivers.go:146-158). Any package of
// the program may add one, so what each adds and logs in with is a fact, and the report is in
// package main. A program that may add a provider whose name isn't seen has no report.
package unregistered

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"maps"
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
)

const (
	social    = "go.laravel.com/auth/social"
	method    = "SocialProvider"
	registrar = "(*go.laravel.com.Registrar)." + method
	options   = "go.laravel.com.Options"
	option    = "SocialProviders"

	words = `%s%s %s for the provider %q, since nothing registers it: %s`
)

// logins are the functions that log in with the provider of their second argument, and what
// each does without one.
var logins = map[string]string{
	social + ".Redirect":     "answers 404",
	social + ".RedirectWith": "answers 404",
	social + ".User":         "gives a 404 error",
	social + ".UserWith":     "gives a 404 error",
}

// builtin are the providers that Laravel has (auth/social/drivers.go), which
// TestTheProvidersAreTheFrameworks holds to its source.
var builtin = []string{"github", "google", "microsoft"}

// A Fact is the providers that a package, and all those that it imports, add and log in
// with. A driver gives a package only the facts of its direct imports, so each has the rest
// too.
type Fact struct {
	// Added are the names that are added, and Open is whether others may be.
	Added []string
	Open  bool
	// Application is whether one of them makes one, with a laravel.Options.
	Application bool
	Logins      []Login
}

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// A Login is a call that logs in with a provider that isn't Laravel's.
type Login struct {
	// Package is the path of the package that has the call, By the function that it calls,
	// Name the provider, and Place the call's package, file, and line, on any machine.
	Package, By, Name, Place string
	at                       analysis.Range
}

// Reports are the reports on a package.
type Reports []analysis.Diagnostic

// Analyzer records the Fact of each package, and gives its Reports.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelsocial",
	Doc:        "find the social login providers that packages add, and the calls that log in with them",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[Reports](),
}

// Run reports each login of a program with a provider that it doesn't register.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports Reports) {
	// The framework reads the options and adds the providers itself.
	// A package that doesn't reach the framework neither adds a provider nor logs in.
	if program.ReadsOptions(pass.Pkg) || !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	fact := read(pass)
	own := fact.Logins
	var below []Login
	seen := map[string]bool{}
	for _, f := range program.Facts(pass) {
		imported := f.Fact.(*Fact)
		fact.Added = append(fact.Added, imported.Added...)
		fact.Open = fact.Open || imported.Open
		fact.Application = fact.Application || imported.Application
		for _, l := range imported.Logins {
			if !seen[l.Place] {
				seen[l.Place] = true
				below = append(below, l)
			}
		}
	}
	slices.Sort(fact.Added)
	fact.Added = slices.Compact(fact.Added)
	slices.SortFunc(below, func(a, b Login) int { return strings.Compare(a.Place, b.Place) })
	fact.Logins = slices.Concat(below, own)
	if fact.Open {
		// No login has a report any more.
		fact.Logins = nil
	}
	if fact.Open || fact.Application || len(fact.Added)+len(fact.Logins) > 0 {
		pass.ExportPackageFact(&fact)
	}
	main := program.Main(pass.Pkg)
	if fact.Open || !fact.Application || main == nil {
		return nil
	}
	added := map[string]bool{}
	for _, name := range slices.Concat(builtin, fact.Added) {
		added[name] = true
	}
	report := func(at analysis.Range, l Login, place string) {
		fix := "add it to laravel.Options.SocialProviders"
		for _, name := range slices.Sorted(maps.Keys(added)) {
			if strings.EqualFold(name, l.Name) {
				fix = "give " + l.By + ` "` + name + `"`
			}
		}
		by := l.By
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: fmt.Sprintf(words, by, place, logins[social+"."+strings.TrimPrefix(by, "social.")], l.Name, fix)})
	}
	for _, l := range own {
		if !added[l.Name] {
			report(l.at, l, "")
		}
	}
	for _, l := range below {
		if !added[l.Name] && hint.Ours(pass, types.NewPackage(l.Package, "")) {
			report(main, l, " at "+l.Place)
		}
	}

	return reports
}

// read finds what a package adds and logs in with. It reads no test.
func read(pass *analysis.Pass) (fact Fact) {
	info := pass.TypesInfo
	// The calls that add a provider, by the name of the method in each.
	direct := map[*ast.Ident]bool{}
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.Preorder([]ast.Node{(*ast.CallExpr)(nil), (*ast.CompositeLit)(nil), (*ast.Ident)(nil)}, func(n ast.Node) {
		if strings.HasSuffix(pass.Fset.Position(n.Pos()).Filename, "_test.go") {
			return
		}
		switch n := n.(type) {
		case *ast.CallExpr:
			fn := typeutil.StaticCallee(info, n)
			if fn == nil {
				return
			}
			if selector, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr); ok && fn.FullName() == registrar && info.Selections[selector].Kind() == types.MethodVal {
				direct[selector.Sel] = true
				if value := info.Types[n.Args[0]].Value; value != nil {
					fact.Added = append(fact.Added, constant.StringVal(value))
				} else {
					fact.Open = true
				}
			}
			if _, ok := logins[fn.FullName()]; !ok || len(n.Args) < 2 {
				return
			}
			value := info.Types[n.Args[1]].Value
			if value == nil || slices.Contains(builtin, constant.StringVal(value)) {
				return
			}
			fact.Logins = append(fact.Logins, Login{
				Package: pass.Pkg.Path(),
				By:      "social." + fn.Name(),
				Name:    constant.StringVal(value),
				Place:   program.Place(pass, n.Pos()),
				at:      n,
			})
		case *ast.CompositeLit:
			t := info.TypeOf(n)
			if len(n.Elts) == 0 || types.TypeString(types.Unalias(t), nil) != options {
				return
			}
			fact.Application = true
			for _, element := range n.Elts {
				pair, ok := element.(*ast.KeyValueExpr)
				if !ok {
					// A literal without keys gives every field.
					fact.Open = true

					return
				}
				if key := pair.Key.(*ast.Ident); key.Name == option {
					direct[key] = true
					names, known := literalNames(info, pair.Value)
					fact.Added, fact.Open = append(fact.Added, names...), fact.Open || !known
				}
			}
		case *ast.Ident:
			// The call or the literal that holds n is read first.
			if !direct[n] && adds(info.Uses[n]) {
				fact.Open = true
			}
		}
	})

	return fact
}

// adds reports whether object is what adds a provider: the option, or a method that takes a
// name and a social.OAuth2, also one of an interface that a registrar implements.
func adds(object types.Object) bool {
	switch object := object.(type) {
	case *types.Var:
		return object.IsField() && object.Name() == option && object.Pkg() != nil && object.Pkg().Path() == "go.laravel.com"
	case *types.Func:
		params := object.Signature().Params()

		return object.Name() == method && params.Len() == 2 && types.TypeString(types.Unalias(params.At(1).Type()), nil) == social+".OAuth2"
	}

	return false
}

// literalNames are the names of a map literal of Options.SocialProviders, and whether it has
// no others.
func literalNames(info *types.Info, e ast.Expr) (names []string, known bool) {
	if info.Types[e].IsNil() {
		return nil, true
	}
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok {
		return nil, false
	}
	for _, element := range literal.Elts {
		value := info.Types[element.(*ast.KeyValueExpr).Key].Value
		if value == nil {
			return names, false
		}
		names = append(names, constant.StringVal(value))
	}

	return names, true
}

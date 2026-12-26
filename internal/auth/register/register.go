// Package register reports the calls of (*laravel.Registrar).SocialProvider of
// go.laravel.com that make laravel.New return an error. Line numbers are those of
// go.laravel.com v0.5.0.
//
// The framework checks the name first, then the provider (package.go:402-410). The names of
// Laravel's own providers are refused in the Register method of a laravel.Package alone: the
// application's Options.Register may replace them (package.go:404). A type with a Register
// method may serve for both, so such a name counts only once a value of the type is listed as
// a package. The list may be in another package, so the names are a fact of the method.
package register

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
	"github.com/mpyw/laravel-go-lint/internal/program"
	"github.com/mpyw/laravel-go-lint/internal/queue/dispatch"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
	"github.com/mpyw/laravel-go-lint/internal/route/pathvalue"
	"github.com/mpyw/laravel-go-lint/internal/testfile"
	"github.com/mpyw/laravel-go-lint/internal/typename"
	"github.com/mpyw/laravel-go-lint/internal/variable"
)

// The framework's words (package.go:405 and :407), which TestTheWordsAreTheFrameworks holds
// to its source.
const (
	taken  = "the social provider name %q is Laravel's: give the package's provider a name of its own"
	noUser = "the social provider %s has no User function: set User, such as to social.UserInfo with the provider's user info URL"
)

const (
	registrar = "go.laravel.com.Registrar"
	method    = "(*" + registrar + ").SocialProvider"
	bundle    = "(*" + registrar + ").Packages"
	options   = "go.laravel.com.Options"
	oauth2    = "go.laravel.com/auth/social.OAuth2"
)

// builtin are the names of Laravel's providers (package.go:404), which the test holds to
// its source too.
var builtin = map[string]bool{"google": true, "github": true, "microsoft": true}

// A Fact is that of a Register method that is certain to add providers with the names of
// Laravel's, and whose type its own package doesn't list.
type Fact struct{ Names []Name }

// A Name is one of Laravel's, and the place where the method gives it, on any machine.
type Name struct{ Name, Place string }

// AFact marks Fact as an analysis fact.
func (*Fact) AFact() {}

// Analyzer records the Fact of each method, and gives the reports of each package.
var Analyzer = &analysis.Analyzer{
	Name:       "laravelproviders",
	Doc:        "find the packages that add social login providers with the names of Laravel's",
	Requires:   []*analysis.Analyzer{inspect.Analyzer},
	Run:        func(pass *analysis.Pass) (any, error) { return check(pass), nil },
	FactTypes:  []analysis.Fact{new(Fact)},
	ResultType: reflect.TypeFor[program.Reports](),
}

// Run reports each call whose name or provider the framework refuses. It reads no test.
func Run(pass *analysis.Pass) {
	for _, d := range pass.ResultOf[Analyzer].(program.Reports) {
		pass.Report(d)
	}
}

func check(pass *analysis.Pass) (reports program.Reports) {
	if program.Framework(pass.Pkg) || !pathvalue.Reaches(pass.Pkg) {
		return nil
	}
	report := func(at ast.Expr, words string) {
		reports = append(reports, analysis.Diagnostic{Pos: at.Pos(), End: at.End(), Message: words})
	}
	// The arguments that are names of Laravel's, by the Register method that gives them.
	refused := map[*types.Func][]ast.Expr{}
	name := func(e ast.Expr) string { return constant.StringVal(pass.TypesInfo.Types[e].Value) }
	var listed []ast.Expr
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	tests := testfile.Of(pass)
	for cur := range in.Root().Preorder((*ast.CallExpr)(nil), (*ast.CompositeLit)(nil)) {
		if tests.Has(cur.Node().Pos()) {
			continue
		}
		call, ok := cur.Node().(*ast.CallExpr)
		if !ok {
			listed = append(listed, packagesOf(pass.TypesInfo, cur.Node().(*ast.CompositeLit))...)

			continue
		}
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn != nil && typename.Function(fn) == bundle {
			listed = append(listed, call.Args...)
		}
		if fn == nil || typename.Function(fn) != method || len(call.Args) != 2 || pass.TypesInfo.Types[call.Args[0]].Value == nil {
			continue
		}
		switch given := name(call.Args[0]); {
		case given == "":
			// Code may compare a constant with "" before it gives it.
			if variable.Literal(call.Args[0]) {
				report(call.Args[0], hint.Add(fmt.Sprintf(taken, given), "give the provider a name"))
			}
		case builtin[given]:
			if register := certainIn(pass.TypesInfo, cur, call); register != nil {
				refused[register] = append(refused[register], call.Args[0])
			}
		case lacksUser(pass.TypesInfo, call.Args[1]):
			report(call.Args[1], fmt.Sprintf(noUser, given))
		}
	}
	said := map[*types.Func]bool{}
	for _, value := range listed {
		// The Register of an interface isn't one that is known.
		register := jobtype.Method(pass.TypesInfo.TypeOf(value), "Register")
		if register == nil || said[register.Origin()] {
			continue
		}
		register = register.Origin()
		said[register] = true
		for _, at := range refused[register] {
			report(at, fmt.Sprintf(taken, name(at)))
		}
		var fact Fact
		if hint.Ours(pass, register.Pkg()) && pass.ImportObjectFact(register, &fact) {
			for _, n := range fact.Names {
				report(value, hint.Add(fmt.Sprintf(taken, n.Name), "the name is at "+n.Place))
			}
		}
	}
	for register, names := range refused {
		if said[register] {
			continue
		}
		var fact Fact
		for _, at := range names {
			fact.Names = append(fact.Names, Name{name(at), program.Place(pass, at.Pos())})
		}
		pass.ExportObjectFact(register, &fact)
	}

	return reports
}

// packagesOf returns the values that a literal of laravel.Options lists as its packages.
func packagesOf(info *types.Info, literal *ast.CompositeLit) []ast.Expr {
	if !typename.Is(info.TypeOf(literal), options) {
		return nil
	}
	for _, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok && pair.Key.(*ast.Ident).Name == "Packages" {
			return dispatch.Elements(info, pair.Value)
		}
	}

	return nil
}

// lacksUser reports whether e is a literal of social.OAuth2 without a User function.
func lacksUser(info *types.Info, e ast.Expr) bool {
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || !typename.Is(info.TypeOf(literal), oauth2) {
		return false
	}
	fields := info.TypeOf(literal).Underlying().(*types.Struct)
	for i, element := range literal.Elts {
		if pair, ok := element.(*ast.KeyValueExpr); ok {
			if pair.Key.(*ast.Ident).Name == "User" {
				return info.Types[pair.Value].IsNil()
			}
		} else if fields.Field(i).Name() == "User" {
			return info.Types[element].IsNil()
		}
	}

	return true
}

// certainIn returns the Register method, of the shape of a laravel.Package's, that is certain
// to make call, which cur is at, on the registrar that it is given, or nil. The call is a
// statement of the method itself, and no statement before it may leave the method: a type
// that is both a package and the application's Register may ask first which of them it is.
func certainIn(info *types.Info, cur inspector.Cursor, call *ast.CallExpr) *types.Func {
	statement := cur.Parent()
	declared, ok := statement.Parent().Parent().Node().(*ast.FuncDecl)
	if !ok || declared.Recv == nil || declared.Name.Name != "Register" {
		return nil
	}
	register := info.Defs[declared.Name].(*types.Func)
	params, results := register.Signature().Params(), register.Signature().Results()
	if params.Len() != 1 || results.Len() != 1 || !typename.Is(params.At(0).Type(), "*"+registrar) {
		return nil
	}
	// A call of the method with a name and a provider selects it from its registrar.
	on, ok := ast.Unparen(ast.Unparen(call.Fun).(*ast.SelectorExpr).X).(*ast.Ident)
	if !ok || info.Uses[on] != params.At(0) {
		return nil
	}
	for _, before := range declared.Body.List {
		if before == statement.Node() {
			break
		}
		leaves := false
		ast.Inspect(before, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				leaves = true
			case *ast.BranchStmt:
				leaves = leaves || n.Tok == token.GOTO
			}

			return !leaves
		})
		if leaves {
			return nil
		}
	}

	return register
}

// Package register reports the calls of (*laravel.Registrar).SocialProvider of
// go.laravel.com that make laravel.New return an error. Line numbers are those of
// go.laravel.com v0.5.0.
//
// The framework checks the name first, then the provider (package.go:402-410). The names of
// Laravel's own providers are refused in the Register method of a laravel.Package alone: the
// application's Options.Register may replace them (package.go:404).
package register

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/mpyw/laravel-go-lint/internal/hint"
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
	oauth2    = "go.laravel.com/auth/social.OAuth2"
)

// builtin are the names of Laravel's providers (package.go:404), which the test holds to
// its source too.
var builtin = map[string]bool{"google": true, "github": true, "microsoft": true}

// Run reports each call whose name or provider the framework refuses. It reads no test.
func Run(pass *analysis.Pass) {
	in := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	in.WithStack([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		call := n.(*ast.CallExpr)
		fn := typeutil.StaticCallee(pass.TypesInfo, call)
		if fn == nil || fn.FullName() != method || len(call.Args) != 2 || strings.HasSuffix(pass.Fset.Position(call.Pos()).Filename, "_test.go") {
			return true
		}
		value := pass.TypesInfo.Types[call.Args[0]].Value
		if value == nil {
			return true
		}
		switch name := constant.StringVal(value); {
		case name == "":
			pass.ReportRangef(call.Args[0], "%s", hint.Add(fmt.Sprintf(taken, name), "the name is empty: give the provider one"))
		case builtin[name]:
			if inPackage(pass.TypesInfo, call, stack) {
				pass.ReportRangef(call.Args[0], taken, name)
			}
		case lacksUser(pass.TypesInfo, call.Args[1]):
			pass.ReportRangef(call.Args[1], noUser, name)
		}

		return true
	})
}

// lacksUser reports whether e is a literal of social.OAuth2 without a User function.
func lacksUser(info *types.Info, e ast.Expr) bool {
	literal, ok := ast.Unparen(e).(*ast.CompositeLit)
	if !ok || types.TypeString(types.Unalias(info.TypeOf(literal)), nil) != oauth2 {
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

// inPackage reports whether call is made on the registrar that a Register method of a
// laravel.Package is given. A method that the code of its package names may get the
// application's registrar, as one that Options.Register is does, so it doesn't count.
func inPackage(info *types.Info, call *ast.CallExpr, stack []ast.Node) bool {
	// A call of the method with a name and a provider selects it from its registrar.
	selector := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	on, ok := ast.Unparen(selector.X).(*ast.Ident)
	if !ok {
		return false
	}
	declared, ok := stack[1].(*ast.FuncDecl)
	if !ok || declared.Recv == nil || declared.Name.Name != "Register" {
		return false
	}
	register := info.Defs[declared.Name].(*types.Func)
	signature := register.Signature()
	if signature.Params().Len() != 1 || signature.Results().Len() != 1 || types.TypeString(signature.Params().At(0).Type(), nil) != "*"+registrar ||
		info.Uses[on] != signature.Params().At(0) {
		return false
	}
	for _, used := range info.Uses {
		if f, ok := used.(*types.Func); ok && f.Origin() == register {
			return false
		}
	}

	return true
}

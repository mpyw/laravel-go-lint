package unregistered

import (
	"go/ast"
	"go/constant"
	"go/types"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTheProvidersAreTheFrameworks holds builtin to the providers that package social has,
// and logins to its functions that take a provider.
func TestTheProvidersAreTheFrameworks(t *testing.T) {
	package_ := framework.Root(t).Imports["go.laravel.com/auth/social"]
	var names []string
	for _, file := range package_.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok || spec.Names[0].Name != "builtins" {
				return true
			}
			for _, element := range spec.Values[0].(*ast.CompositeLit).Elts {
				names = append(names, constant.StringVal(package_.TypesInfo.Types[element.(*ast.KeyValueExpr).Key].Value))
			}

			return false
		})
	}
	slices.Sort(names)
	if !slices.Equal(names, builtin) {
		t.Errorf("the framework has %q, not %q", names, builtin)
	}
	scope := package_.Types.Scope()
	provider := scope.Lookup("Provider").Type()
	var functions []string
	for _, name := range scope.Names() {
		object := scope.Lookup(name)
		if f, ok := object.(*types.Func); ok && object.Exported() && f.Signature().Params().Len() > 1 && f.Signature().Params().At(1).Type() == provider &&
			types.TypeString(f.Signature().Params().At(0).Type(), nil) == "*go.laravel.com/web.Request" {
			functions = append(functions, social+"."+name)
		}
	}
	for _, name := range functions {
		if _, ok := logins[name]; !ok {
			t.Errorf("%s takes a provider and isn't read", name)
		}
	}
	if len(functions) != len(logins) {
		t.Errorf("the framework takes a provider in %q", functions)
	}
}

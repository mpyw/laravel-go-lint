package params

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"maps"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// paramsOf is the method that reads the parameters of a named route.
const paramsOf = generator + "paramsOf"

// frameworkPackages are web, and urls, which it imports.
func frameworkPackages(t *testing.T) []*packages.Package {
	t.Helper()
	web := framework.Routing(t).Imports["go.laravel.com/web"]

	return []*packages.Package{web, web.Imports["go.laravel.com/urls"]}
}

// TestFunctionsAreTheFrameworks holds functions to the framework's source: it
// has each exported function and method of urls and web that hands its last,
// variadic parameter to paramsOf as it is, and no other.
func TestFunctionsAreTheFrameworks(t *testing.T) {
	got := map[string]bool{}
	for fn, places := range framework.Handed(frameworkPackages(t), paramsOf, 1) {
		if !fn.Exported() {
			continue
		}
		sig := fn.Signature()
		if last := sig.Params().Len() - 1; !sig.Variadic() || len(places) != 1 || !places[last] {
			t.Errorf("%s hands on its parameters %v, not only its last, variadic one", fn.FullName(), places)
		}
		got[fn.FullName()] = true
	}
	if !maps.Equal(got, functions) {
		t.Errorf("the framework reads the parameters of\n%v\nbut functions holds\n%v", got, functions)
	}
}

// TestParametersAreReadAsTheFrameworkDoes holds the conditions that Run
// mirrors, their order, and the words of the reports to the framework's source.
func TestParametersAreReadAsTheFrameworkDoes(t *testing.T) {
	want := fmt.Sprintf(`{
	if len(params) == 1 {
		if values, ok := params[0].(Params); ok {
			return values, nil
		}
		if len(fields) == 1 {
			for name := range fields {
				return Params{name: params[0]}, nil
			}
		}
	}
	if len(fields) > 1 && len(params) > 0 && g.RouteParameter != nil {
		if _, named := params[0].(string); !named {
			return g.modelParams(fields, params)
		}
	}

	if len(params)%%2 != 0 {
		return nil, errors.New(%q)
	}

	values := make(Params, len(params)/2)
	for i := 0; i < len(params); i += 2 {
		key, ok := params[i].(string)
		if !ok {
			return nil, fmt.Errorf(%q, params[i])
		}
		values[key] = params[i+1]
	}

	return values, nil
}`, notPairs, notString)
	pkgs := frameworkPackages(t)
	var body *ast.BlockStmt
	for fn, fd := range framework.Declared(pkgs) {
		if fn.FullName() == paramsOf {
			body = fd.Body
		}
	}
	if body == nil {
		t.Fatalf("the framework has no %s", paramsOf)
	}
	var got bytes.Buffer
	if err := format.Node(&got, pkgs[0].Fset, body); err != nil {
		t.Fatal(err)
	}
	if got.String() != want {
		t.Errorf("%s is\n%s\nnot\n%s", paramsOf, got.String(), want)
	}
}

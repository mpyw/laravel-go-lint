package parameter

import (
	"go/ast"
	"maps"
	"reflect"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFacts(t *testing.T) {
	for _, fact := range []analysis.Fact{new(Fact), new(Sets)} {
		fact.AFact()
		if !slices.ContainsFunc(Analyzer.FactTypes, func(f analysis.Fact) bool { return reflect.TypeOf(f) == reflect.TypeOf(fact) }) {
			t.Errorf("the analyzer lists the facts %v, without %T", Analyzer.FactTypes, fact)
		}
	}
}

// TestReadersAreTheFrameworks holds readers to the framework's source: beside PathValue
// itself, it has each exported method of web.Request, and each exported function that
// takes a model.Request, that reads a parameter.
func TestReadersAreTheFrameworks(t *testing.T) {
	got := map[string]int{"(*net/http.Request).PathValue": 0}
	for fn, decl := range framework.Declared(framework.All(t)) {
		sig := fn.Signature()
		params := sig.Params()
		at := -1
		switch {
		case !fn.Exported():
		case sig.Recv() != nil && sig.Recv().Type().String() == "*go.laravel.com/web.Request":
			at = 0
		case params.Len() > 0 && params.At(0).Type().String() == "go.laravel.com/model.Request":
			at = 1
		}
		if at < 0 {
			continue
		}
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok && slices.Contains([]string{"PathValue", "FromRoute", "FromRouteBy"}, sel.Sel.Name) {
				got[fn.FullName()] = at
			}

			return true
		})
	}
	if !maps.Equal(got, readers) {
		t.Errorf("the framework reads parameters in %v, but readers holds %v", got, readers)
	}
}

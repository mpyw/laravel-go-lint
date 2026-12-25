package exclusion

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestGlobalsAreTheFrameworks holds globals to the middleware that
// newMiddleware gives the global stack.
func TestGlobalsAreTheFrameworks(t *testing.T) {
	var got []string
	for _, f := range framework.Root(t).Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			pair, ok := n.(*ast.KeyValueExpr)
			if !ok || types.ExprString(pair.Key) != "Global" {
				return true
			}
			for _, e := range pair.Value.(*ast.CompositeLit).Elts {
				got = append(got, strings.TrimPrefix(types.ExprString(e.(*ast.CompositeLit).Type), "middleware."))
			}

			return true
		})
	}
	if !slices.Equal(got, globals) {
		t.Errorf("the framework runs %v globally, but the list is %v", got, globals)
	}
}

//declscope:namespace named

package named

import (
	"go/ast"
	"go/constant"
	"reflect"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestThePagesAreTheFrameworks holds pagesLinked and pagesUnfilled to the framework's list
// of the pages that auth's emails link to, and to its words.
func TestThePagesAreTheFrameworks(t *testing.T) {
	guard := framework.Root(t).Imports["go.laravel.com/internal/authguard"]
	text := func(e ast.Expr) string { return constant.StringVal(guard.TypesInfo.Types[e].Value) }
	listed := map[string][]string{}
	words := false
	for _, file := range guard.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				if n.Names[0].Name != "pages" {
					return true
				}
				for _, page := range n.Values[0].(*ast.CompositeLit).Elts {
					fields := page.(*ast.CompositeLit).Elts
					row := []string{text(fields[1]), text(fields[2])}
					for _, param := range fields[3].(*ast.CompositeLit).Elts {
						row = append(row, text(param))
					}
					listed[text(fields[0])] = row
				}
			case *ast.BasicLit:
				value := guard.TypesInfo.Types[n].Value
				words = words || value != nil && value.Kind() == constant.String && constant.StringVal(value) == "auth: "+pagesUnfilled
			}

			return true
		})
	}
	ours := map[string][]string{}
	for name, page := range pagesLinked {
		ours[name] = slices.Concat([]string{page.links, page.example}, page.params)
	}
	if !reflect.DeepEqual(ours, listed) {
		t.Errorf("pagesLinked is %q, but the framework lists %q", ours, listed)
	}
	if !words {
		t.Error("the framework doesn't say pagesUnfilled")
	}
}

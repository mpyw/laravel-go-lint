package column

import (
	"go/ast"
	"go/types"
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/search/declared"
)

// TestMethodsAreTheFrameworks holds methods to the framework's source: it has each
// exported method of search.Builder with a parameter called column, and no other but
// WhereEqIf. A method that sorts calls order, and one that takes any number of columns
// has a column of its own without one.
func TestMethodsAreTheFrameworks(t *testing.T) {
	got := map[string]method{}
	for _, f := range framework.Search(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || !fd.Name.IsExported() || types.ExprString(fd.Recv.List[0].Type) != "*Builder[T]" {
				continue
			}
			for i, param := range fd.Type.Params.List {
				if param.Names[0].Name != "column" {
					continue
				}
				if i > 0 {
					got[fd.Name.Name] = method{}
					continue
				}
				m := method{use: declared.Filter}
				ast.Inspect(fd.Body, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok && types.ExprString(call.Fun) == "b.order" {
						m.use = declared.Sort
					}

					return true
				})
				if _, ok := param.Type.(*ast.Ellipsis); ok {
					m.fallback = "created_at"
				}
				got[fd.Name.Name] = m
			}
		}
	}
	want := maps.Clone(methods)
	want["WhereEqIf"] = method{}
	if !maps.Equal(got, want) {
		t.Errorf("the framework takes columns in\n%v\nbut methods holds\n%v", got, want)
	}
}

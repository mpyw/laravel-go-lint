package chain

import (
	"go/ast"
	"go/types"
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTerminalsAreTheFrameworks holds terminals to the framework's source: it has each
// exported method of search.Builder that takes a context, and no other.
func TestTerminalsAreTheFrameworks(t *testing.T) {
	got := map[string]bool{}
	for _, f := range framework.Search(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || !fd.Name.IsExported() || types.ExprString(fd.Recv.List[0].Type) != "*Builder[T]" {
				continue
			}
			for _, param := range fd.Type.Params.List {
				if types.ExprString(param.Type) == "context.Context" {
					got[fd.Name.Name] = true
				}
			}
		}
	}
	if !maps.Equal(got, terminals) {
		t.Errorf("the framework runs a search with\n%v\nbut terminals holds\n%v", got, terminals)
	}
}

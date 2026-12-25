package widened

import (
	"go/ast"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestOrsAreTheFrameworks holds ors to the framework's source: it has each exported
// method of model.Builder whose name starts with Or, but for those that order, and
// the two that aren't reported.
func TestOrsAreTheFrameworks(t *testing.T) {
	var got []string
	for _, f := range framework.Model(t).Syntax {
		for _, decl := range f.Decls {
			fd, ok := decl.(*ast.FuncDecl)
			if !ok || fd.Recv == nil || !strings.HasPrefix(fd.Name.Name, "Or") || strings.HasPrefix(fd.Name.Name, "OrderBy") {
				continue
			}
			if star, ok := fd.Recv.List[0].Type.(*ast.StarExpr); ok {
				if index, ok := star.X.(*ast.IndexExpr); ok && index.X.(*ast.Ident).Name == "Builder" {
					got = append(got, fd.Name.Name)
				}
			}
		}
	}
	want := []string{"OrWhereBelongsTo", "OrHaving"}
	for name := range ors {
		want = append(want, name)
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the builder has %v, and ors with the two left out has %v", got, want)
	}
}

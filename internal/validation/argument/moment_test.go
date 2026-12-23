package argument

import (
	"go/ast"
	"maps"
	"strconv"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestMomentsAreTheFrameworks holds moments to the framework's source: it has
// each function of package rule that calls dated, with the name that it gives,
// and no other. Each only gives dated its one parameter, as it is.
func TestMomentsAreTheFrameworks(t *testing.T) {
	got := map[string]string{}
	for fn, fd := range framework.Declared([]*packages.Package{framework.Rule(t)}) {
		ast.Inspect(fd, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			if callee, ok := call.Fun.(*ast.Ident); !ok || callee.Name != "dated" {
				return true
			}
			got[fn.FullName()], _ = strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
			given, ok := call.Args[1].(*ast.Ident)
			if params := fn.Signature().Params(); !ok || params.Len() != 1 || params.At(0).Name() != given.Name || len(fd.Body.List) != 1 {
				t.Errorf("%s does more than give its parameter to dated", fn.FullName())
			}

			return true
		})
	}
	if !maps.Equal(got, moments) {
		t.Errorf("the framework's rules that compare moments are\n%v\nbut moments has\n%v", got, moments)
	}
}

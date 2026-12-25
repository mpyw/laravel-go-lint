package table

import (
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestActionsAreTheFrameworks holds actions to the framework's source: the list of actions in
// Resource and in Singleton, whose paths are made of the variables collection, member, and uri.
func TestActionsAreTheFrameworks(t *testing.T) {
	pkg := framework.Routing(t)
	starts := map[string]string{"collection": "", "uri": "", "member": "/*"}
	text := func(e ast.Expr) string {
		if value := pkg.TypesInfo.Types[e].Value; value != nil {
			return constant.StringVal(value)
		}
		t.Fatalf("%s isn't a constant", types.ExprString(e))

		return ""
	}
	got := map[string]map[string]action{}
	for fn, decl := range framework.Declared([]*packages.Package{pkg}) {
		if fn.Name() != "Resource" && fn.Name() != "Singleton" {
			continue
		}
		got[fn.Name()] = map[string]action{}
		ast.Inspect(decl.Body, func(n ast.Node) bool {
			literal, ok := n.(*ast.CompositeLit)
			if !ok || len(literal.Elts) != 4 {
				return true
			}
			var a action
			for _, e := range literal.Elts[1].(*ast.CompositeLit).Elts {
				a.methods = append(a.methods, text(e))
			}
			uri := literal.Elts[2]
			if sum, ok := uri.(*ast.BinaryExpr); ok {
				uri, a.path = sum.X, text(sum.Y)
			}
			start, ok := starts[types.ExprString(uri)]
			if !ok {
				t.Fatalf("%s starts the path of an action", types.ExprString(uri))
			}
			a.path = start + a.path
			field := literal.Elts[3].(*ast.SelectorExpr).Sel.Name
			if text(literal.Elts[0]) != strings.ToLower(field) {
				t.Errorf("the action %s has the handler %s", text(literal.Elts[0]), field)
			}
			got[fn.Name()][field] = a

			return false
		})
	}
	if !reflect.DeepEqual(got, actions) {
		t.Errorf("the framework's actions are %v, but actions holds %v", got, actions)
	}
}

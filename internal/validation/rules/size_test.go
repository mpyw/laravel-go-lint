// The test of size.go reads what that file declares, so it joins its namespace.
//
//declscope:namespace rules

package rules

import (
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestSizeRulesAreTheFrameworks holds sizeRules to the framework's source: it
// has each exported function of package rule that makes a Check with a sizeOp,
// or gives compared a comparison, and no other. The rule of dates that one of
// the last comes with gives dated the same comparison.
func TestSizeRulesAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t)
	got := map[string]string{}
	// sizes and dates hold the function with each comparison.
	sizes, dates := map[token.Token]string{}, map[token.Token]string{}
	for fn, fd := range framework.Declared([]*packages.Package{pkg}) {
		if fn.Signature().Recv() != nil || !fn.Exported() {
			continue
		}
		var helper string
		var operator token.Token
		ast.Inspect(fd.Body, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.KeyValueExpr:
				if key, ok := n.Key.(*ast.Ident); ok && key.Name == "sizeOp" {
					got[fn.Name()] = ""
				}
			case *ast.Ident:
				if called, ok := pkg.TypesInfo.Uses[n].(*types.Func); ok && called.Pkg() == pkg.Types {
					helper = called.Name()
				}
			case *ast.BinaryExpr:
				operator = n.Op
			}

			return true
		})
		switch helper {
		case "compared":
			sizes[operator] = fn.Name()
		case "dated":
			dates[operator] = fn.Name()
		}
	}
	for operator, name := range sizes {
		if dates[operator] == "" {
			t.Errorf("no rule compares dates as %s compares sizes, with %s", name, operator)
		}
		got[name] = dates[operator]
	}
	if !maps.Equal(got, sizeRules) {
		t.Errorf("the framework's rules of a size are\n%v\nbut sizeRules has\n%v", got, sizeRules)
	}
}

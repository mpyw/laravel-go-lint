package register

import (
	"go/ast"
	"go/constant"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTheWordsAreTheFrameworks holds the words and the names of Laravel's providers to the
// framework's (*laravel.Registrar).SocialProvider.
func TestTheWordsAreTheFrameworks(t *testing.T) {
	root := framework.Root(t)
	var texts []string
	var refused []string
	for _, file := range root.Syntax {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Name.Name != "SocialProvider" || fn.Recv == nil {
				continue
			}
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				e, ok := n.(ast.Expr)
				if !ok {
					return true
				}
				if value := root.TypesInfo.Types[e].Value; value != nil && value.Kind() == constant.String {
					switch e.(type) {
					case *ast.BasicLit:
						texts = append(texts, constant.StringVal(value))
					case *ast.SelectorExpr:
						refused = append(refused, constant.StringVal(value))
					}
				}

				return true
			})
		}
	}
	for _, words := range []string{taken, noUser} {
		if !slices.Contains(texts, words) {
			t.Errorf("the framework doesn't say %q", words)
		}
	}
	if len(refused) != len(builtin) || slices.ContainsFunc(refused, func(name string) bool { return !builtin[name] }) {
		t.Errorf("the framework refuses %q, not %v", refused, builtin)
	}
}

func TestFact(*testing.T) { new(Fact).AFact() }

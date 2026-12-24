package listener

import (
	"go/ast"
	"go/types"
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// TestModelEventsAreTheFrameworks holds modelEvents to the framework's source: they are
// the types that the model package gives (*event.Dispatcher).Dispatch, each as a value
// whose type argument is the type parameter of the write, which is the model.
func TestModelEventsAreTheFrameworks(t *testing.T) {
	pkg := framework.Model(t)
	got := map[string]bool{}
	for _, f := range pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || fn.Sel.Name != "Dispatch" {
				return true
			}
			event := pkg.TypesInfo.TypeOf(call.Args[1])
			named, ok := event.(*types.Named)
			if !ok || named.TypeArgs().Len() != 1 {
				t.Errorf("the model package dispatches a %s", event)
				return true
			}
			if _, ok := named.TypeArgs().At(0).(*types.TypeParam); !ok {
				t.Errorf("the model package dispatches a %s", event)
			}
			got[jobtype.Spell(event)] = true

			return true
		})
	}
	if !maps.Equal(got, modelEvents) {
		t.Errorf("the model package dispatches %v, but modelEvents holds %v", got, modelEvents)
	}
}

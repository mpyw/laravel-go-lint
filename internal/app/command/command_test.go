package command

import (
	"go/ast"
	"go/types"
	"maps"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// TestMethodsAreTheFrameworks holds the methods to the framework's source: they are
// those of laravel.Command, and those of the interfaces with one method that the root
// package asserts a command to.
func TestMethodsAreTheFrameworks(t *testing.T) {
	root := framework.Root(t)
	command := root.Types.Scope().Lookup("Command").Type()
	gotRequired := map[string]string{}
	for m := range command.Underlying().(*types.Interface).Methods() {
		gotRequired[m.Name()] = jobtype.Signature(command, m.Name())
	}
	if !maps.Equal(gotRequired, required) {
		t.Errorf("a command has the methods %v, but required is %v", gotRequired, required)
	}

	got := map[string][2]string{}
	for _, f := range root.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			assertion, ok := n.(*ast.TypeAssertExpr)
			if !ok || !types.Identical(root.TypesInfo.TypeOf(assertion.X), command) {
				return true
			}
			asserted := root.TypesInfo.TypeOf(assertion.Type)
			for m := range asserted.Underlying().(*types.Interface).Methods() {
				source := m.Name() + strings.TrimPrefix(types.TypeString(m.Signature(), (*types.Package).Name), "func")
				got[m.Name()] = [2]string{jobtype.Signature(asserted, m.Name()), source}
			}

			return true
		})
	}
	want := map[string][2]string{}
	for _, m := range methods {
		want[m.name] = [2]string{m.signature, m.source}
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework asks a command for %v, but methods has %v", got, want)
	}
}

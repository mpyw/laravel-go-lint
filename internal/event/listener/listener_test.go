package listener

import (
	"go/ast"
	"go/types"
	"maps"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFact(t *testing.T) {
	var fact analysis.Fact = new(Fact)
	fact.AFact()
	if len(Analyzer.FactTypes) != 1 || reflect.TypeOf(Analyzer.FactTypes[0]) != reflect.TypeOf(fact) {
		t.Errorf("the analyzer lists the facts %v, without %T", Analyzer.FactTypes, fact)
	}
}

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

// TestAuthEventsAreTheFrameworks holds authEvents to the framework's source: they are the
// types with a type argument that the auth package dispatches, each as a value whose type
// argument is a type parameter, and that one is an auth.Authenticatable.
func TestAuthEventsAreTheFrameworks(t *testing.T) {
	pkg := framework.Auth(t)
	got := map[string]bool{}
	for _, f := range pkg.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			fn, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || !strings.HasPrefix(fn.Sel.Name, "Dispatch") {
				return true
			}
			event, ok := pkg.TypesInfo.TypeOf(call.Args[1]).(*types.Named)
			switch {
			case !ok:
				t.Errorf("the auth package dispatches a %s", pkg.TypesInfo.TypeOf(call.Args[1]))
			case event.TypeArgs().Len() > 0:
				user, ok := event.TypeArgs().At(0).(*types.TypeParam)
				if !ok || !strings.HasSuffix(user.Constraint().String(), "/auth.Authenticatable") && !strings.HasSuffix(user.Constraint().String(), "/auth.MustVerifyEmail") {
					t.Errorf("the auth package dispatches a %s", event)
				}
				got[jobtype.Spell(event)] = true
			}

			return true
		})
	}
	if !maps.Equal(got, authEvents) {
		t.Errorf("the auth package dispatches %v, but authEvents holds %v", got, authEvents)
	}
}

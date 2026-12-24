package optional

import (
	"go/ast"
	"go/types"
	"maps"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// TestMethodsAreTheFrameworks holds the methods to the framework's source: they are
// the method of broadcast.Event, and those of the interfaces without a name that event,
// broadcast, and the root package assert a value to.
func TestMethodsAreTheFrameworks(t *testing.T) {
	got := map[string]string{}
	for _, pkg := range framework.All(t) {
		switch pkg.PkgPath {
		case "go.laravel.com/broadcast":
			event := pkg.Types.Scope().Lookup("Event").Type()
			got[broadcasts.name] = jobtype.Signature(event, broadcasts.name)
		case "go.laravel.com/event", "go.laravel.com":
		default:
			continue
		}
		for _, f := range pkg.Syntax {
			ast.Inspect(f, func(n ast.Node) bool {
				assertion, ok := n.(*ast.TypeAssertExpr)
				if !ok || assertion.Type == nil {
					return true
				}
				asserted, ok := pkg.TypesInfo.TypeOf(assertion.Type).(*types.Interface)
				if !ok || asserted.NumMethods() != 1 {
					return true
				}
				if name := asserted.Method(0).Name(); !slices.Contains(unrelated, name) {
					got[name] = jobtype.Signature(asserted, name)
				}

				return true
			})
		}
	}
	want := map[string]string{}
	for _, m := range append([]method{broadcasts, atDispatch, shouldQueue}, shaping...) {
		want[m.name] = m.signature()
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework asks for the methods %v, but the lists are %v", got, want)
	}
}

// unrelated are the methods that the root package asks of other values than an event or
// a listener's job, such as a command.
var unrelated = []string{"Signals", "Arguments", "Aliases", "IsBoolFlag", "LongRunning", "WithTicks", "Shutdown"}

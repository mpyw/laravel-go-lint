package optional

import (
	"go/ast"
	"go/constant"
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
	for _, m := range append([]method{broadcasts, atDispatch, shouldQueue}, checked...) {
		want[m.name] = m.signature()
	}
	if !maps.Equal(got, want) {
		t.Errorf("the framework asks for the methods %v, but the lists are %v", got, want)
	}
}

// TestTheCheckedMethodsAreTheFrameworks compares them, in their order and as a report
// writes them, with the list that a broadcaster reads.
func TestTheCheckedMethodsAreTheFrameworks(t *testing.T) {
	broadcast := framework.Root(t).Imports["go.laravel.com/broadcast"]
	var got []string
	for _, f := range broadcast.Syntax {
		ast.Inspect(f, func(n ast.Node) bool {
			spec, ok := n.(*ast.ValueSpec)
			if !ok || spec.Names[0].Name != "optionalBroadcastMethods" {
				return true
			}
			for _, element := range spec.Values[0].(*ast.CompositeLit).Elts {
				fields := element.(*ast.CompositeLit).Elts
				got = append(got, constant.StringVal(broadcast.TypesInfo.Types[fields[len(fields)-1]].Value))
			}

			return false
		})
	}
	var want []string
	for _, m := range checked {
		want = append(want, m.source())
	}
	if !slices.Equal(got, want) {
		t.Errorf("a broadcaster checks %q, but the list is %q", got, want)
	}
}

// unrelated are the methods that the root package asks of other values than an event or
// a listener's job, such as a command.
var unrelated = []string{"Signals", "Arguments", "Aliases", "IsBoolFlag", "LongRunning", "WithTicks", "Shutdown"}

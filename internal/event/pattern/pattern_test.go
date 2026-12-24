package pattern

import (
	"maps"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestRegistrationsAreTheFrameworks holds registrations to the framework's source: it
// has each exported method of routing.Channels whose first parameter is called pattern.
func TestRegistrationsAreTheFrameworks(t *testing.T) {
	got := map[string]bool{}
	for fn := range framework.Declared([]*packages.Package{framework.Routing(t)}) {
		sig := fn.Signature()
		if sig.Recv() == nil || !fn.Exported() || sig.Recv().Type().String() != "*go.laravel.com/routing.Channels" {
			continue
		}
		if params := sig.Params(); params.Len() > 0 && params.At(0).Name() == "pattern" {
			got[fn.FullName()] = true
		}
	}
	if !maps.Equal(got, registrations) {
		t.Errorf("the framework takes patterns in %v, but registrations holds %v", got, registrations)
	}
}

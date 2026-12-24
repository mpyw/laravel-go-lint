package given

import (
	"go/types"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/queue/jobtype"
)

// others are the functions of the framework with a second parameter called event that
// deliver no event.
var others = map[string]bool{
	"(*go.laravel.com/event.Dispatcher).HasListeners": true,
}

// TestTakersAreTheFrameworks holds takers to the framework's source: it has each
// exported function of event and broadcast whose second parameter is called event, but
// for others.
func TestTakersAreTheFrameworks(t *testing.T) {
	got := map[string]bool{}
	for _, fn := range exported(t, "go.laravel.com/event", "go.laravel.com/broadcast") {
		if params := fn.Signature().Params(); params.Len() > 1 && params.At(1).Name() == "event" {
			got[fn.FullName()] = true
		}
	}
	want := maps.Clone(takers)
	maps.Copy(want, others)
	if !maps.Equal(got, want) {
		t.Errorf("the framework takes events in %v, but takers and others hold %v", got, want)
	}
}

// TestMakersAreTheFrameworks holds makers to the framework's source: it has each
// exported function of event and the root package that takes a function and returns a
// listener.
func TestMakersAreTheFrameworks(t *testing.T) {
	got := map[string]bool{}
	for _, fn := range exported(t, "go.laravel.com/event", "go.laravel.com") {
		sig := fn.Signature()
		if sig.Recv() != nil || sig.TypeParams().Len() == 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
			continue
		}
		if _, ok := sig.Params().At(0).Type().(*types.Signature); ok && strings.HasSuffix(jobtype.Spell(sig.Results().At(0).Type()), "Listener") {
			got[fn.FullName()] = true
		}
	}
	if !maps.Equal(got, makers) {
		t.Errorf("the framework makes listeners in %v, but makers holds %v", got, makers)
	}
}

// exported returns the exported functions and methods of the packages at paths.
func exported(t *testing.T, paths ...string) (out []*types.Func) {
	for fn := range framework.Declared(framework.All(t)) {
		if fn.Exported() && slices.Contains(paths, fn.Pkg().Path()) {
			out = append(out, fn)
		}
	}

	return out
}

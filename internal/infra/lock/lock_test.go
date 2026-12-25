package lock

import (
	"go/types"
	"maps"
	"slices"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

func cachePackage(t *testing.T) *packages.Package {
	t.Helper()

	return framework.Queue(t).Imports["go.laravel.com/cache"]
}

// Each time.Duration that a function which makes a lock, or a method of a lock, takes
// is a lifetime or a wait.
func TestDurationsAreTheFrameworks(t *testing.T) {
	want := map[string]int{}
	for fn := range framework.Declared([]*packages.Package{cachePackage(t)}) {
		name, params := fn.FullName(), fn.Signature().Params()
		if name != cache+"Lock" && name != "(*go.laravel.com/cache.Cache).Lock" && !ofLock(fn) || !fn.Exported() {
			continue
		}
		for i := range params.Len() {
			if types.TypeString(params.At(i).Type(), nil) == "time.Duration" {
				want[name] = i
			}
		}
	}
	got := maps.Clone(lifetimes)
	maps.Copy(got, waits)
	if !maps.Equal(got, want) {
		t.Errorf("the durations of a lock are %v, not %v", want, got)
	}
}

// Each method of a lock takes it, or is idle.
func TestMethodsAreTheFrameworks(t *testing.T) {
	var want []string
	for fn := range framework.Declared([]*packages.Package{cachePackage(t)}) {
		if ofLock(fn) && fn.Exported() {
			want = append(want, fn.Name())
		}
	}
	slices.Sort(want)
	if got := slices.Sorted(slices.Values(slices.Concat(takers, idle))); !slices.Equal(got, want) {
		t.Errorf("the methods of a lock are %v, not %v", want, got)
	}
}

func ofLock(fn *types.Func) bool {
	recv := fn.Signature().Recv()

	return recv != nil && types.TypeString(recv.Type(), nil) == "*"+cache+"AtomicLock"
}

package raw

import (
	"go/types"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// left are the functions of the framework that take a raw text and aren't in takers, with
// the reason.
var left = map[string]string{
	"(*go.laravel.com/db.Column).StoredAs":  "a migration has no request",
	"(*go.laravel.com/db.Column).VirtualAs": "a migration has no request",
	"(*go.laravel.com/db.Column).Using":     "a migration has no request",
}

// TestTakersAreTheFrameworks holds takers to the framework's source. Each function of db and
// model that has a parameter of the type string called sql, query, or expression takes a
// text as it is, and each of process that has one called script.
func TestTakersAreTheFrameworks(t *testing.T) {
	found := map[string]int{}
	for fn := range framework.Declared(framework.All(t)) {
		names := map[string][]string{
			dbPath: {"sql", "query", "expression", "statement"}, "go.laravel.com/model": {"sql", "query", "expression"},
			"go.laravel.com/process": {"script"},
		}[fn.Pkg().Path()]
		if !fn.Exported() || fn.Signature().Recv() != nil && !exported(fn.Signature().Recv().Type()) {
			continue
		}
		for i := range fn.Signature().Params().Len() {
			if param := fn.Signature().Params().At(i); slices.Contains(names, param.Name()) && types.Unalias(param.Type()) == types.Typ[types.String] {
				found[fn.FullName()] = i
			}
		}
	}
	for name, at := range found {
		if taker, ok := takers[name]; ok == (left[name] != "") || taker.at != at && ok {
			t.Errorf("%s takes a text at %d, and takers has it: %t, at %d", name, at, ok, taker.at)
		}
	}
	for name, taker := range takers {
		if _, ok := found[name]; !ok && taker.in <= shell {
			t.Errorf("no function of the framework is %s", name)
		}
	}
	for name := range left {
		if _, ok := found[name]; !ok {
			t.Errorf("no function of the framework is %s, which is left out", name)
		}
	}
}

func exported(t types.Type) bool {
	if pointer, ok := t.(*types.Pointer); ok {
		t = pointer.Elem()
	}

	return t.(*types.Named).Obj().Exported()
}

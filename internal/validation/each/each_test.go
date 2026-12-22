package each

import (
	"go/types"
	"maps"
	"testing"

	"golang.org/x/tools/go/packages"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTargetsAreTheFrameworks holds targets to the framework's source: it has
// each exported function of web and validation that takes a list of
// FieldRules, and no other. The parameter before the list is the form.
func TestTargetsAreTheFrameworks(t *testing.T) {
	web := framework.Routing(t).Imports["go.laravel.com/web"]
	got := map[string]int{}
	for _, pkg := range []*packages.Package{web, web.Imports["go.laravel.com/validation"]} {
		for _, obj := range pkg.TypesInfo.Defs {
			fn, ok := obj.(*types.Func)
			if !ok || !fn.Exported() || !fn.Signature().Variadic() {
				continue
			}
			params := fn.Signature().Params()
			last := params.Len() - 1
			if types.TypeString(params.At(last).Type(), nil) != "[]go.laravel.com/validation.FieldRules" {
				continue
			}
			got[fn.FullName()] = last - 1
			if name := params.At(last - 1).Name(); name != "dst" && name != "target" {
				t.Errorf("%s takes %s before the rules, which isn't a form", fn.FullName(), name)
			}
		}
	}
	if !maps.Equal(got, targets) {
		t.Errorf("the framework's functions that take rules are\n%v\nbut targets has\n%v", got, targets)
	}
}

// The test of custom.go reads what that file declares, so it joins its
// namespace.
//
//declscope:namespace custom

package argument

import (
	"go/types"
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestCustomMethodsAreTheFrameworks holds customMethods to the framework's
// source: validation asserts a rule's value to an interface of each, and no
// other method without parameters that gives a bool.
func TestCustomMethodsAreTheFrameworks(t *testing.T) {
	pkg := framework.Rule(t).Imports["go.laravel.com/validation"]
	got := map[string]bool{}
	for expr, tv := range pkg.TypesInfo.Types {
		iface, ok := tv.Type.(*types.Interface)
		if !ok || !tv.IsType() || iface.NumMethods() != 1 || expr == nil {
			continue
		}
		sig := iface.Method(0).Signature()
		if sig.Params().Len() == 0 && sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
			got[iface.Method(0).Name()] = true
		}
	}
	want := map[string]bool{}
	for _, method := range customMethods {
		want[method.name] = true
	}
	if !maps.Equal(got, want) {
		t.Errorf("validation asserts a rule to %v, but customMethods has %v", got, want)
	}
}

// TestCustomRulesAreTheFrameworks holds customRules to the framework's source:
// it has each exported function of package rule that takes rules, with the
// place of the first.
func TestCustomRulesAreTheFrameworks(t *testing.T) {
	scope := framework.Rule(t).Types.Scope()
	got := map[string]int{}
	for _, name := range scope.Names() {
		fn, ok := scope.Lookup(name).(*types.Func)
		if !ok || !fn.Exported() {
			continue
		}
		for i := range fn.Signature().Params().Len() {
			param := fn.Signature().Params().At(i).Type()
			if list, ok := param.(*types.Slice); ok {
				param = list.Elem()
			}
			if types.TypeString(param, nil) == "go.laravel.com/validation.Rule" {
				got[name] = i
				break
			}
		}
	}
	if !maps.Equal(got, customRules) {
		t.Errorf("the framework's functions that take rules are %v, but customRules has %v", got, customRules)
	}
}

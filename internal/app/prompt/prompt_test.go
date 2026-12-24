package prompt

import (
	"go/types"
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestKindsAreTheFrameworks holds the prompts that are read to the exported
// methods of *console.Console that take options. A prompt takes its context and
// its question first, then what it has to choose from, if anything. One that
// gives several answers gives a slice. That only a search refuses a default, the
// oracle shows.
func TestKindsAreTheFrameworks(t *testing.T) {
	named := framework.Console(t).Types.Scope().Lookup("Console").Type().(*types.Named)
	found := map[string]kind{}
	for method := range named.Methods() {
		signature := method.Signature()
		if !method.Exported() || !signature.Variadic() {
			continue
		}
		params := signature.Params()
		if types.TypeString(params.At(params.Len()-1).Type(), nil) != "[]go.laravel.com/console.Option" {
			continue
		}
		_, many := signature.Results().At(0).Type().(*types.Slice)
		found[method.Name()] = kind{choices: params.Len() == 4, many: many, search: method.Name() == "Search"}
	}
	if !maps.Equal(kinds, found) {
		t.Errorf("the prompts that take options are %v, but kinds is %v", found, kinds)
	}
}

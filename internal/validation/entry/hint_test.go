// This test is of the hint of entry.go, so it joins its namespace.
//
//declscope:namespace entry

package entry

import (
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/framework"
	"github.com/mpyw/laravel-go-lint/internal/validation/form"
)

// TestAroundHintNamesNoFieldOfAnotherModule gives aroundHint a misplaced Sometimes of
// another module. No package that the fixtures import has one.
func TestAroundHintNamesNoFieldOfAnotherModule(t *testing.T) {
	validation := framework.Routing(t).Imports["go.laravel.com/web"].Imports["go.laravel.com/validation"].Types
	sometimes, err := types.Instantiate(nil, validation.Scope().Lookup("Sometimes").Type(), []types.Type{types.Typ[types.String]}, true)
	if err != nil {
		t.Fatal(err)
	}
	pass := &analysis.Pass{Pkg: types.NewPackage("example.com/app", "app")}
	for path, want := range map[string]string{
		"example.com/app": "declare Tags as validation.Sometimes[[]string]",
		"example.com/lib": "",
	} {
		tags := types.NewField(token.NoPos, types.NewPackage(path, "p"), "Tags", types.NewSlice(sometimes), false)
		if got := aroundHint(pass, &form.Problem{Type: sometimes, Places: []types.Object{tags}}); got != want {
			t.Errorf("aroundHint of a field of %s is %q, want %q", path, got, want)
		}
	}
}

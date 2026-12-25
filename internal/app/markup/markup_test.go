package markup

import (
	"go/ast"
	"slices"
	"strconv"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestTheGrammarIsTheFrameworks compares the names that a tag may hold with those of
// the framework's source.
func TestTheGrammarIsTheFrameworks(t *testing.T) {
	got := map[string][]string{}
	for _, f := range framework.Console(t).Syntax {
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range gd.Specs {
				v, ok := spec.(*ast.ValueSpec)
				if !ok || len(v.Values) != 1 {
					continue
				}
				lit, ok := v.Values[0].(*ast.CompositeLit)
				if !ok {
					continue
				}
				for _, element := range lit.Elts {
					if pair, ok := element.(*ast.KeyValueExpr); ok {
						element = pair.Key
					}
					if basic, ok := element.(*ast.BasicLit); ok {
						s, err := strconv.Unquote(basic.Value)
						if err != nil {
							t.Fatal(err)
						}
						got[v.Names[0].Name] = append(got[v.Names[0].Name], s)
					}
				}
			}
		}
	}
	for name, want := range map[string][]string{"markupOptions": options, "ansiNames": ansiNames, "palette": families, "shades": shades} {
		if !slices.Equal(slices.Sorted(slices.Values(got[name])), slices.Sorted(slices.Values(want))) {
			t.Errorf("the framework's %s are %q, not %q", name, got[name], want)
		}
	}
}

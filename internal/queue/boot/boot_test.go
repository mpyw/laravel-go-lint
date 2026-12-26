package boot

import (
	"go/ast"
	"go/constant"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFact(t *testing.T) {
	fact := new(Fact)
	fact.AFact()
	if !slices.ContainsFunc(Analyzer.FactTypes, func(f analysis.Fact) bool { _, ok := f.(*Fact); return ok }) {
		t.Errorf("the analyzer lists the facts %v, without its own", Analyzer.FactTypes)
	}
}

// TestTheNamesAreTheFrameworks compares the methods that a value must not have on its
// pointer alone, in their order, with the lists that define reads.
func TestTheNamesAreTheFrameworks(t *testing.T) {
	for _, tt := range []struct {
		pkg, list string
		names     []string
	}{
		{"go.laravel.com/queue", "jobMethodNames", jobNames},
		{"go.laravel.com/workflow", "workflowMethodNames", workflowNames},
	} {
		pkg := framework.Root(t).Imports[tt.pkg]
		var got []string
		for _, f := range pkg.Syntax {
			ast.Inspect(f, func(n ast.Node) bool {
				if spec, ok := n.(*ast.ValueSpec); ok && spec.Names[0].Name == tt.list {
					for _, element := range spec.Values[0].(*ast.CompositeLit).Elts {
						got = append(got, constant.StringVal(pkg.TypesInfo.Types[element].Value))
					}
				}

				return true
			})
		}
		if !slices.Equal(got, tt.names) {
			t.Errorf("%s of %s has %q, but the list is %q", tt.list, tt.pkg, got, tt.names)
		}
	}
}

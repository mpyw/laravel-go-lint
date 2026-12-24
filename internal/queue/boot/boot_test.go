package boot_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/queue/boot"
)

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFact(t *testing.T) {
	fact := new(boot.Fact)
	fact.AFact()
	if !slices.ContainsFunc(boot.Analyzer.FactTypes, func(f analysis.Fact) bool { _, ok := f.(*boot.Fact); return ok }) {
		t.Errorf("the analyzer lists the facts %v, without its own", boot.Analyzer.FactTypes)
	}
}

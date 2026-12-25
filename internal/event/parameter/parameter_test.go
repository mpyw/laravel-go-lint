package parameter

import "testing"

// A driver keeps only the facts that an analyzer lists.
func TestAnalyzerListsItsFacts(t *testing.T) {
	fact := new(Fact)
	fact.AFact()
	if len(Analyzer.FactTypes) != 1 || Analyzer.FactTypes[0].(*Fact) == nil {
		t.Errorf("the analyzer lists the facts %v, not %T", Analyzer.FactTypes, fact)
	}
}

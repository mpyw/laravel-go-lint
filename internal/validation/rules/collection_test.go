package rules

import (
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestCollectionRulesAreTheFrameworks holds collectionRules to the framework's
// source: it has each exported function and variable of package rule that asks
// whether the value is a list, itself or through keysOf, and no other. In and
// NotIn take one value or a list, through everyItem and matchesScalar.
func TestCollectionRulesAreTheFrameworks(t *testing.T) {
	got := reaching(framework.Rule(t), map[string]bool{"isList": true}, map[string]bool{"everyItem": true, "matchesScalar": true})
	if !maps.Equal(got, collectionRules) {
		t.Errorf("the framework's rules of a list are\n%v\nbut collectionRules has\n%v", got, collectionRules)
	}
}

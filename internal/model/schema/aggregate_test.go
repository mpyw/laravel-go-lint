package schema

import (
	"maps"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// The aggregate functions a tag may name, and the kinds of field the
// message names for each, are the framework's.
func TestAggregateKindsAreTheFrameworks(t *testing.T) {
	want := framework.StringMap(t, "aggregateKinds")
	if !maps.Equal(aggregateKinds, want) {
		t.Errorf("aggregateKinds is %v, but the framework's is %v", aggregateKinds, want)
	}
}

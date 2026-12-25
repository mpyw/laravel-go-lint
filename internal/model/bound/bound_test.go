package bound_test

import (
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/mpyw/laravel-go-lint/internal/model/bound"
)

// A driver takes only a type with this method as a fact.
func TestRuledIsAFact(t *testing.T) {
	var fact analysis.Fact = &bound.Ruled{}
	fact.AFact()
}

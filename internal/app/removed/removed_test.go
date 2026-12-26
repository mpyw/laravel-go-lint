package removed

import (
	"go/types"
	"slices"
	"testing"

	"github.com/mpyw/laravel-go-lint/internal/framework"
)

// TestSettingsAreTheFrameworks holds settings to the exported fields of laravel.Middleware that
// aren't stacks. Read what the framework does with a new one before you add its name: a
// setting that adds a middleware to a stack, or takes one out, needs a check of its own.
func TestSettingsAreTheFrameworks(t *testing.T) {
	var want []string
	for field := range framework.Root(t).Types.Scope().Lookup("Middleware").Type().Underlying().(*types.Struct).Fields() {
		if field.Exported() && Named(field.Type(), webPath) != "Stack" {
			want = append(want, field.Name())
		}
	}
	if !slices.Equal(settings, want) {
		t.Errorf("the settings are %q, but the framework has %q", settings, want)
	}
}

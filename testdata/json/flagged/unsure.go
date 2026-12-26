package flagged

import (
	"context"

	"go.laravel.com/feature"
)

// Unsure defines flags whose values aren't known.
func Unsure[V any](resolve func(context.Context, feature.Global) (V, error)) {
	_ = feature.Define("a", resolve)
	_ = feature.Define[feature.Global, any]("b", nil)
}

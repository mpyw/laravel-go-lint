package paired

import (
	"context"
	"fmt"

	"go.laravel.com/log"
	"go.laravel.com/tracing"
)

// Recorder has a With of its own, which may do anything with what it is given.
type Recorder struct{}

// With isn't log.With.
func (Recorder) With(ctx context.Context, _ ...any) context.Context { return ctx }

func both() (context.Context, string) { return context.Background(), "tenant" }

func give(ctx context.Context) (context.Context, string, string) { return ctx, "Popular", "user.id" }

// Generic may be given a string.
func Generic[T any, S ~string](ctx context.Context, t T, s S) context.Context {
	return log.With(log.With(ctx, t), s)
}

// Unsure are calls that the analyzer leaves alone. The oracle doesn't run them.
var Unsure = []func(ctx context.Context, unknown any, named fmt.Stringer){
	// What an interface holds may be a string, or a slog.Attr.
	func(ctx context.Context, unknown any, _ fmt.Stringer) { _ = log.With(ctx, unknown) },
	func(ctx context.Context, _ any, named fmt.Stringer) { _ = log.With(ctx, named) },
	// So the argument after it may be its value.
	func(ctx context.Context, unknown any, _ fmt.Stringer) { _ = log.With(ctx, unknown, 7) },
	func(ctx context.Context, unknown any, _ fmt.Stringer) { _ = log.With(ctx, unknown, "tenant") },
	// A slice is given as it is.
	func(ctx context.Context, _ any, _ fmt.Stringer) { _ = log.With(ctx, []any{"tenant"}...) },
	// One call gives every argument.
	func(context.Context, any, fmt.Stringer) { _ = log.With(both()) },
	func(ctx context.Context, _ any, _ fmt.Stringer) { _, _ = tracing.Start(give(ctx)) },
	// The function is another one, or may be.
	func(ctx context.Context, _ any, _ fmt.Stringer) { _ = Recorder{}.With(ctx, "tenant") },
	func(ctx context.Context, _ any, _ fmt.Stringer) {
		with := log.With
		_ = with(ctx, "tenant")
	},
}

// Package task is the application's own. Its functions have the names of
// go.laravel.com/task's, but take any limit and no functions.
package task

import "context"

// Map returns the items as they are.
func Map[T any](_ context.Context, items []T, _ int, _ func(context.Context, T) (T, error)) ([]T, error) {
	return items, nil
}

// First returns a zero T when it is given no functions.
func First[T any](_ context.Context, _ ...func(context.Context) (T, error)) (T, error) {
	var zero T

	return zero, nil
}

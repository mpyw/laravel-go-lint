package literal

import (
	"testing"

	"go.laravel.com/web"
)

// A test may show that a literal matches nothing.
func TestRemove(t *testing.T) {
	stack := web.Stack{web.MiddlewareFunc(Stamp)}
	stack.Remove(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	if len(stack) != 1 {
		t.Fatal(stack.Names())
	}
}

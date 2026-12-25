package literal

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Named is a middleware of a type of its own, which is told apart by it.
type Named func()

// Handle passes the request on.
func (Named) Handle(r *web.Request, next web.Next) *web.Response { return next(r) }

// Generic is a middleware of a generic type.
type Generic[T any] struct{}

// Handle passes the request on.
func (Generic[T]) Handle(r *web.Request, next web.Next) *web.Response { return next(r) }

// Local is a middleware of a type of this package.
type Local struct{}

// Handle passes the request on.
func (Local) Handle(r *web.Request, next web.Next) *web.Response { return next(r) }

func wrap(f web.MiddlewareFunc) web.Middleware { return f }

// Unsure are calls that the analyzer can't decide about.
func Unsure(route *routing.Router, stack web.Stack, skipped []web.Middleware) {
	route.Without(skipped...)
	route.Without(Named(func() {}))
	route.Without(Generic[int]{})
	route.Without(Local{})
	route.Without(wrap(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	remove := stack.Remove
	remove(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	(*web.Stack).Remove(&stack, web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
	route.Middleware(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response { return next(r) }))
}

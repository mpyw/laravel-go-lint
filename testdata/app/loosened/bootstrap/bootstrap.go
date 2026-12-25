// Package bootstrap has a hook that sets a stack, so that what an application adds may be
// its only one.
package bootstrap

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// Change leaves the web routes without a default middleware.
func Change(m *laravel.Middleware) {
	m.Web = web.Stack{}
}

// Clear takes out the middleware of a list, and Reset replaces them all.
func Clear(m *laravel.Middleware, list []web.Middleware) {
	m.Remove(list...)
}

// Reset starts again.
func Reset(m *laravel.Middleware) {
	*m = laravel.Middleware{}
}

// Options adds to the stack.
var Options = laravel.Options{Middleware: func(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(middleware.ValidateCSRFToken{Except: []string{"webhooks/*"}})
}}

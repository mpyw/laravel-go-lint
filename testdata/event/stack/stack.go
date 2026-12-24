// Package stack holds the middleware of an application.
package stack

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"example.com/app/event/tenancy"
)

// Middleware adds the one of package tenancy.
func Middleware(m *laravel.Middleware, _ *config.Config) {
	m.Web.Append(web.MiddlewareFunc(tenancy.Tenant))
}

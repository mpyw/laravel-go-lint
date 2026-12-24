// Package tenancy holds a middleware that sets a parameter of each request.
package tenancy

import "go.laravel.com/web"

// Tenant names the tenant of each request.
func Tenant(r *web.Request, next web.Next) *web.Response {
	r.SetPathValue("tenant", "7")

	return next(r)
}

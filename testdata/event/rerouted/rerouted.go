// Package rerouted sets a parameter itself, so a callback may read one that no pattern has.
package rerouted

import (
	"go.laravel.com"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Tenant is a middleware that names the tenant of each request.
func Tenant(r *web.Request, next web.Handler) *web.Response {
	r.SetPathValue("tenant", "7")

	return next(r)
}

// Routes has a channel for the tenant.
func Routes() laravel.Routes {
	return laravel.Routes{Channels: func(channel *routing.Channels) {
		channel.PrivateRequest("orders", func(r *web.Request) (bool, error) { return r.PathValue("tenant") == "7", nil })
	}}
}

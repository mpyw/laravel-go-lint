package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/skeleton/mistaken/handlers/verification"
	"example.com/app/auth/skeleton/mistaken/models"
)

// API are the stateless routes, whose clients send a token.
func API(route *routing.Router, _ *config.Config) {
	route.Get("/version", func(*web.Request) *web.Response { return web.Text("1") })
	route.Middleware(auth.Via(models.ClientOf)).Get("/verify/{id}/{hash}", verification.Store).Name("verification.verify")
}

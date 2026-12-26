// Package routes registers the pages that auth's emails link to, in functions that
// package linked gives to Laravel.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Page answers each route.
func Page(*web.Request) *web.Response { return web.NoContent() }

// Web lacks the parameters, and is reported where it is given.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/reset-password", Page).Name("password.reset")
	route.Get("/verify-email/{id}", Page).Name("verification.verify")
}

// Stateless is given as API routes, whose paths start with the prefix.
func Stateless(route *routing.Router, _ *config.Config) {
	route.Get("/reset-password", Page).Name("password.reset")
}

// Starter registers the pages as the framework says to.
func Starter(route *routing.Router, _ *config.Config) {
	route.Get("/reset-password/{token}", Page).Name("password.reset")
	route.Get("/verify-email/{id}/{hash}", Page).Name("verification.verify")
}

// Package routes registers routes as a new application does: in functions of
// the shape that Laravel takes, which package bootstrap gives to it. It imports
// the handlers, whose calls are reported here.
package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/route/named/handlers"
)

// Web registers the routes of the pages.
func Web(route *routing.Router, _ *config.Config) {
	route.Get("/orders", handlers.Show).Name("orders.index")
	route.Get("/orders/{order}", handlers.Show).Name("orders.show")    // want `route "orders\.show": missing the "order" parameter, in the calls at example\.com/app/route/named/handlers/handlers\.go:20, example\.com/app/route/named/mail/mail\.go:13`
	route.Get("/refunds/{refund}", handlers.Show).Name("refunds.show") // want `route "refunds\.show": missing the "refund" parameter, in the call at example\.com/app/route/named/handlers/handlers\.go:25`
}

// Staff registers a Resource under a prefix that is known here, so a call to
// staff.teams.index doesn't tell of another.
func Staff(route *routing.Router, _ *config.Config) {
	staff := route.Prefix("/staff").Name("staff.")
	staff.Name("all.").Resource("teams", routing.Resource{Index: handlers.Show})
	staff.Get("/{member}", handlers.Show).Name("show") // want `route "staff\.show": missing the "member" parameter, in the call at example\.com/app/route/named/handlers/handlers\.go:28`
}

// API registers the routes of the API.
func API(route *routing.Router, _ *config.Config) {
	route.Get("/orders/{order}/items/{item}", handlers.Show).Name("api.items.show") // want `route "api\.items\.show": missing the "order" parameter, in the calls at example\.com/app/route/named/handlers/handlers\.go:24, example\.com/app/route/named/mail/mail\.go:14; missing the "item" parameter, in the call at example\.com/app/route/named/handlers/handlers\.go:23`
}

// Legacy registers the routes of an older application. A call below two routes
// is reported at the first.
func Legacy(route *routing.Router, _ *config.Config) {
	route.Get("/legacy/{refund}", handlers.Show).Name("refunds.show")
}

// Redirect answers with a call that this package has itself.
func Redirect(*web.Request) *web.Response {
	return web.RedirectRoute("orders.show") // want `route "orders\.show": missing the "order" parameter`
}

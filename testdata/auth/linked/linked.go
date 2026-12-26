// Package linked gives Laravel applications whose pages that auth's emails link to may lack
// a parameter that the links fill.
package linked

import (
	"go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"example.com/app/auth/linked/routes"
)

func page(*web.Request) *web.Response { return web.NoContent() }

// Imported gives the functions of another package.
func Imported() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{
		Web: routes.Web, // want `the route named password\.reset is /reset-password, so password reset links can't fill its \{token\} parameter: give it a path such as /reset-password/\{token\}(?<hint> \(the route is at example\.com/app/auth/linked/routes/routes\.go:16\))$` `the route named verification\.verify is /verify-email/\{id\}, so verification links can't fill its \{hash\} parameter: give it a path such as /verify-email/\{id\}/\{hash\}(?<hint> \(the route is at example\.com/app/auth/linked/routes/routes\.go:17\))$`
	}}
}

// Prefixed gives API routes, whose paths start with /api or with APIPrefix.
func Prefixed() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{
		API: routes.Stateless, // want `the route named password\.reset is /api/reset-password, so password reset links can't fill its \{token\} parameter: give it a path such as /reset-password/\{token\}(?<hint> \(the route is at example\.com/app/auth/linked/routes/routes\.go:22\))$`
	}}
}

// Versioned names the prefix of its API routes.
func Versioned() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{
		APIPrefix: "v1/",
		API:       routes.Stateless, // want `the route named password\.reset is /v1/reset-password, so password reset links can't fill its \{token\} parameter: give it a path such as /reset-password/\{token\}(?<hint> \(the route is at example\.com/app/auth/linked/routes/routes\.go:22\))$`
	}}
}

// Local gives a function of this package, which is reported at the route.
func Local() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: LocalRoutes}}
}

// LocalRoutes lacks both parameters.
func LocalRoutes(route *routing.Router, _ *config.Config) {
	route.Get("/verify-email", page).Name("verification.verify") // want `the route named verification\.verify is /verify-email, so verification links can't fill its \{id\} parameter: give it a path such as /verify-email/\{id\}/\{hash\}` `the route named verification\.verify is /verify-email, so verification links can't fill its \{hash\} parameter: give it a path such as /verify-email/\{id\}/\{hash\}`
}

// Grouped names and prefixes the route in a group.
func Grouped() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Bare: GroupedRoutes}}
}

// GroupedRoutes lacks the token.
func GroupedRoutes(route *routing.Router, _ *config.Config) {
	route.Name("password.").Prefix("/password").Group(func(route *routing.Router) {
		route.Get("/reset", page).Name("reset") // want `the route named password\.reset is /password/reset, so password reset links can't fill its \{token\} parameter: give it a path such as /reset-password/\{token\}`
	})
}

// Fine gives routes that the framework takes: the parameters may be optional, and a domain
// or a prefix may have them.
func Fine() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: routes.Starter}}
}

// Optional gives a path with an optional token.
func Optional() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: optional}}
}

func optional(route *routing.Router, _ *config.Config) {
	route.Get("/reset-password/{token?}", page).Name("password.reset")
	route.Get("/verify-email/{id:uuid}/{hash}", page).Name("verification.verify")
}

// Hosted has the parameters in domains.
func Hosted() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: hosted}}
}

func hosted(route *routing.Router, _ *config.Config) {
	route.Domain("{token}.example.com").Get("/reset-password", page).Name("password.reset")
	route.Domain("{id}.example.com").Get("/verify-email/{hash}", page).Name("verification.verify")
}

// Mounted has the token in APIPrefix.
func Mounted() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{APIPrefix: "/t/{token}", API: routes.Stateless}}
}

// Renamed gives a prefix of names, so that no email links to the route.
func Renamed() laravel.Options {
	return laravel.Options{Routes: laravel.Routes{Web: renamed}}
}

func renamed(route *routing.Router, _ *config.Config) {
	route.Name("admin.").Get("/reset-password", page).Name("password.reset")
}

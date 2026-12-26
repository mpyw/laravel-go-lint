// Package logins logs users in with social providers, as the handlers of an application do.
package logins

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// A Case is a login.
type Case = func(r *web.Request) *web.Response

// Cases are the logins of the application of package handlers.
var Cases = []Case{Listed, Added, Builtin, Missing, Cased, Callback, With, Both, Dynamic, Unset}

// Routes are the routes of a web application, which registers them itself and in a function
// that it gives its router.
func Routes(route *routing.Router, cfg *config.Config) {
	route.Get("/listed", Listed)
	route.Get("/added", Added)
	route.Get("/builtin", Builtin)
	route.Get("/missing", Missing)
	route.Get("/cased", Cased)
	route.Get("/dynamic", Dynamic)
	route.Get("/unset", Unset)
	route.Get("/helped", Helped)
	route.Get("/literal", func(r *web.Request) *web.Response { return social.Redirect(r, "gitee") })
	route.Prefix("/callback").Group(callbacks)
	route.Prefix("/v2/callback").Group(callbacks)
	if cfg.App.Debug {
		route.Get("/sometimes", Sometimes)
	}
}

func callbacks(route *routing.Router) {
	route.Get("/user", Callback)
	route.Get("/with", With)
	route.Get("/both", Both)
}

// Listed logs in with a provider of Options.SocialProviders.
func Listed(r *web.Request) *web.Response {
	return social.Redirect(r, "gitlab")
}

// Added logs in with a provider that a package adds.
func Added(r *web.Request) *web.Response {
	return social.Redirect(r, "okta")
}

// Builtin logs in with Laravel's.
func Builtin(r *web.Request) *web.Response {
	if _, err := social.User(r, "google"); err != nil && r.Method == "POST" {
		return web.Fail(err)
	}

	return social.Redirect(r, social.GitHub)
}

// Missing logs in with a provider that nothing adds.
func Missing(r *web.Request) *web.Response {
	return social.Redirect(r, "bitbucket")
}

// Cased writes a name in another case.
func Cased(r *web.Request) *web.Response {
	return social.Redirect(r, "Google")
}

// Callback reads the user of a provider that nothing adds.
func Callback(r *web.Request) *web.Response {
	_, err := social.User(r, "bitbucket")

	return web.Fail(err)
}

// With gives options.
func With(r *web.Request) *web.Response {
	return social.RedirectWith(r, "GitLab", social.Options{})
}

// Both gives options to the callback.
func Both(r *web.Request) *web.Response {
	_, err := social.UserWith(r, "slack", social.Options{})

	return web.Fail(err)
}

// Dynamic takes the provider from the route. The analyzer is silent.
func Dynamic(r *web.Request) *web.Response {
	return social.Redirect(r, social.Provider(r.PathValue("provider")))
}

// provider is empty in this build.
const provider = ""

// Unset asks first whether the build has a provider. The analyzer is silent.
func Unset(r *web.Request) *web.Response {
	if provider == "" {
		return web.NoContent()
	}

	return social.Redirect(r, provider)
}

// Unrouted has no route. The analyzer is silent on it, and on the next ones.
func Unrouted(r *web.Request) *web.Response {
	return social.Redirect(r, "bitbucket")
}

// Sometimes has a route only when the application is debugged.
func Sometimes(r *web.Request) *web.Response {
	return social.Redirect(r, "bitbucket")
}

// Helped logs in with another function.
func Helped(r *web.Request) *web.Response { return Unrouted(r) }

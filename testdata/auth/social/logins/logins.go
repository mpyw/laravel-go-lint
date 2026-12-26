// Package logins logs users in with social providers, as the handlers of an application do.
package logins

import (
	"go.laravel.com/auth/social"
	"go.laravel.com/web"
)

// A Case is a login.
type Case = func(r *web.Request) (*web.Response, error)

// Cases are the logins of the application of package handlers.
var Cases = []Case{Listed, Added, Builtin, Missing, Cased, Callback, With, Both, Dynamic}

// Listed logs in with a provider of Options.SocialProviders.
func Listed(r *web.Request) (*web.Response, error) {
	return social.Redirect(r, "gitlab"), nil
}

// Added logs in with a provider that a package adds.
func Added(r *web.Request) (*web.Response, error) {
	return social.Redirect(r, "okta"), nil
}

// Builtin logs in with Laravel's.
func Builtin(r *web.Request) (*web.Response, error) {
	if _, err := social.User(r, "google"); err != nil && r.Method == "POST" {
		return nil, err
	}

	return social.Redirect(r, social.GitHub), nil
}

// Missing logs in with a provider that nothing adds.
func Missing(r *web.Request) (*web.Response, error) {
	return social.Redirect(r, "bitbucket"), nil
}

// Cased writes a name in another case.
func Cased(r *web.Request) (*web.Response, error) {
	return social.Redirect(r, "Google"), nil
}

// Callback reads the user of a provider that nothing adds.
func Callback(r *web.Request) (*web.Response, error) {
	_, err := social.User(r, "bitbucket")

	return nil, err
}

// With gives options.
func With(r *web.Request) (*web.Response, error) {
	return social.RedirectWith(r, "GitLab", social.Options{}), nil
}

// Both gives options to the callback.
func Both(r *web.Request) (*web.Response, error) {
	_, err := social.UserWith(r, "slack", social.Options{})

	return nil, err
}

// Dynamic takes the provider from the route. The analyzer is silent.
func Dynamic(r *web.Request) (*web.Response, error) {
	return social.Redirect(r, social.Provider(r.PathValue("provider"))), nil
}

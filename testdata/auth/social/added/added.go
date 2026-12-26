// Command added logs in with the providers of package logins.
package main // the wants of this program are on its main function

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"example.com/app/auth/social/handlers"
	"example.com/app/auth/social/logins"
)

func main() { // want `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:36 answers 404 for the provider "bitbucket", since nothing registers it: add it to laravel\.Options\.SocialProviders` `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:41 answers 404 for the provider "Google", since nothing registers it: give social\.Redirect "google"` `social\.User at example\.com/app/auth/social/logins/logins\.go:46 gives a 404 error for the provider "bitbucket", since nothing registers it: add it to laravel\.Options\.SocialProviders` `social\.RedirectWith at example\.com/app/auth/social/logins/logins\.go:53 answers 404 for the provider "GitLab", since nothing registers it: give social\.RedirectWith "gitlab"` `social\.UserWith at example\.com/app/auth/social/logins/logins\.go:58 gives a 404 error for the provider "slack", since nothing registers it: add it to laravel\.Options\.SocialProviders`
	app, err := laravel.New(handlers.Options())
	_, _ = app, err
	_ = logins.Cases
}

// Own logs in here, where the call is reported.
func Own(r *web.Request) {
	_ = social.Redirect(r, "gitea") // want `social\.Redirect answers 404 for the provider "gitea", since nothing registers it: add it to laravel\.Options\.SocialProviders`
}

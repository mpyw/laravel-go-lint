// Command added logs in with the providers of package logins.
package main // the wants of this program are on its main function

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"example.com/app/auth/social/handlers"
	"example.com/app/auth/social/logins"
)

func main() { // want `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:28 answers 404 for the provider "gitee", since nothing registers it: add it to laravel\.Options\.SocialProviders` `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:63 answers 404 for the provider "bitbucket", since nothing registers it: add it to laravel\.Options\.SocialProviders` `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:68 answers 404 for the provider "Google", since nothing registers it: give social\.Redirect "google"` `social\.User at example\.com/app/auth/social/logins/logins\.go:73 gives a 404 error for the provider "bitbucket", since nothing registers it: add it to laravel\.Options\.SocialProviders` `social\.RedirectWith at example\.com/app/auth/social/logins/logins\.go:80 answers 404 for the provider "GitLab", since nothing registers it: give social\.RedirectWith "gitlab"` `social\.UserWith at example\.com/app/auth/social/logins/logins\.go:85 gives a 404 error for the provider "slack", since nothing registers it: add it to laravel\.Options\.SocialProviders`
	options := handlers.Options()
	options.Routes = laravel.Routes{Web: logins.Routes}
	app, err := laravel.New(options)
	_, _ = app, err
}

// Own logs in here, where the call is reported.
func Own(r *web.Request) {
	_ = social.Redirect(r, "gitea") // want `social\.Redirect answers 404 for the provider "gitea", since nothing registers it: add it to laravel\.Options\.SocialProviders`
}

// Command added logs in with the providers of package logins.
package main // the wants of this program are on its main function

import (
	"go.laravel.com"
	"go.laravel.com/auth/social"
	"go.laravel.com/web"

	"example.com/app/auth/social/handlers"
)

func main() { // want `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:28 answers 404, since no provider has the name "gitee": add it to laravel\.Options\.SocialProviders` `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:63 answers 404, since no provider has the name "bitbucket": add it to laravel\.Options\.SocialProviders` `social\.Redirect at example\.com/app/auth/social/logins/logins\.go:68 answers 404, since no provider has the name "Google": write "google"` `social\.User at example\.com/app/auth/social/logins/logins\.go:73 gives a 404 error, since no provider has the name "bitbucket": add it to laravel\.Options\.SocialProviders` `social\.RedirectWith at example\.com/app/auth/social/logins/logins\.go:80 answers 404, since no provider has the name "GitLab": write "gitlab"` `social\.UserWith at example\.com/app/auth/social/logins/logins\.go:85 gives a 404 error, since no provider has the name "slack": add it to laravel\.Options\.SocialProviders`
	app, err := laravel.New(handlers.Options())
	_, _ = app, err
}

// Own logs in here, where the call is reported.
func Own(r *web.Request) {
	_ = social.Redirect(r, "gitea") // want `social\.Redirect answers 404, since no provider has the name "gitea": add it to laravel\.Options\.SocialProviders`
}
